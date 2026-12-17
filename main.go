package main

import (
	"bank/internal/admin"
	"bank/internal/api"
	"bank/internal/api/versioning"
	"bank/internal/auth"
	"bank/internal/database"
	"bank/internal/environment"
	"bank/internal/gateway"
	"bank/internal/gateway/webrtc"
	"bank/internal/settings"
	"bank/internal/tls"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	env, err := environment.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.New(env.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	if err := settings.InitAdminCredentials(db); err != nil {
		log.Fatal(err)
	}
	if err := settings.InitAPIUrls(db); err != nil {
		log.Fatal(err)
	}
	jwtConfig, err := settings.LoadJWTConfig(db)
	if err != nil {
		log.Fatal(err)
	}

	refreshJWT := auth.NewJWTManager(
		jwtConfig.Secret,
		jwtConfig.RefreshTTL,
		auth.TokenTypeRefresh,
	)

	accessJWT := auth.NewJWTManager(
		jwtConfig.Secret,
		jwtConfig.AccessTTL,
		auth.TokenTypeAccess,
	)

	router := newRouter(api.NewDependencies(db, refreshJWT, accessJWT))

	panel := &http.Server{
		Addr:         net.JoinHostPort(env.AdminHost, strconv.Itoa(env.AdminPort)),
		Handler:      admin.NewHandler(db),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  time.Minute,
	}
	go func() {
		log.Printf("admin panel: http://%s", panel.Addr)
		log.Fatal(panel.ListenAndServe())
	}()

	addr := net.JoinHostPort(env.Host, strconv.Itoa(env.Port))

	gateway.StartPublisher(db)

	err = webrtc.Start(db, router)

	if err != nil {
		panic(err)
	}

	disableTls := os.Getenv("BANK_DISABLE_TLS")
	disableTlsBool := false
	if disableTls == "true" || disableTls == "1" {
		disableTlsBool = true
	}

	if !disableTlsBool {
		tlsConfig, err := tls.GetTLSConfig(db)

		if err != nil {
			panic(err)
		}

		server := &http.Server{
			Addr:      addr,
			Handler:   router,
			TLSConfig: tlsConfig,
		}

		log.Fatal(server.ListenAndServeTLS("", ""))
	} else {
		log.Fatal(router.Run(addr))
	}
}

func newRouter(deps *api.Dependencies) *gin.Engine {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Authorization", "Content-Type", versioning.HeaderAPIVersion, "Idempotency-Key"},
		MaxAge:          24 * time.Hour,
	}))
	versioning.RegisterVersionedRoutes(router.Group("/api"), versioning.GetVersionedEndpoints(deps))
	return router
}
