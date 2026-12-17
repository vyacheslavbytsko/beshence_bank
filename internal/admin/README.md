# Registration settings

1. Configure the bank using [`.env.example`](../../.env.example). Set `BANK_DATABASE_URL` to your PostgreSQL connection URL. The example uses `BANK_HOST=0.0.0.0`, `BANK_PORT=27462`, `BANK_ADMIN_HOST=127.0.0.1` and `BANK_ADMIN_PORT=27461`. Both hosts and both ports are required. Start the bank.
2. Open the [local panel](http://127.0.0.1:27461/). For a remote server, use an SSH tunnel such as `ssh -N -L 27461:127.0.0.1:27461 user@server`.
3. Sign in with the initial username `admin` and password `admin`.
4. Select the registration methods and click **Save**. Uncheck all methods to close registration. Existing users can still sign in.

`BANK_HOST` selects the local address for the public HTTP or HTTPS API. `BANK_ADMIN_HOST` selects the address for the separate HTTP admin panel. Use a host or IP address without a scheme or port.

Keep `BANK_ADMIN_HOST=127.0.0.1` for local access. Anyone who can reach the panel can sign in with the initial credentials until they are changed.

On startup, the bank fills in missing `bank_admin_username` and `bank_admin_password_hash` entries in the PostgreSQL `settings` table. It preserves existing entries. The password uses the Argon2id format produced by `auth.HashPassword`. The panel checks these credentials on each request using HTTP Basic authentication. There is no credential change endpoint.

## Startup settings

The bank reads these keys from the PostgreSQL `settings` table at startup. The admin panel does not expose them.

| Key | Stored format | Behavior when absent |
| --- | --- | --- |
| `bank_jwt_secret` | Signing secret as text | Generate 32 random bytes, encode as unpadded Base64url and save once |
| `bank_access_jwt_ttl_seconds` | Positive integer in seconds | 3600 (1 hour) |
| `bank_refresh_jwt_ttl_seconds` | Positive integer in seconds | 604800 (7 days) |
| `bank_public_urls` | JSON array such as `["https://bank.example.com/api"]` | Empty list |

Only the generated secret is persisted automatically. The bank always adds `gateway://gateway.beshence.com` to the published URLs.

The bank ignores previous environment values. When upgrading, a newly generated signing secret invalidates existing access and refresh tokens. Users will need to sign in again.

## Adding a registration method

Implement a handler that checks for the method ID in `settings.EnabledRegistrationMethods` before creating an account. Add the ID and label to [RegistrationMethods](../settings/registration.go). The panel automatically displays a new checkbox. The method stays disabled until an admin selects it.

`GET /api/ping` lists the enabled IDs in `auth.register.methods`. The `settings` table stores them as a JSON array under `bank_registration_methods`. An empty array closes registration. If the setting is absent, only `usernameAndPassword` is enabled.
