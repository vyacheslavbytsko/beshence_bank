const login = document.getElementById("login");
const username = document.getElementById("username");
const password = document.getElementById("password");
const registration = document.getElementById("registration");
const methods = document.getElementById("methods");
const logout = document.getElementById("logout");
const notice = document.getElementById("notice");
const save = registration.querySelector("button");
let authorization;
let enabled;

function selected() {
  return Array.from(methods.querySelectorAll("input:checked"), input => input.value);
}

function update() {
  const values = selected();
  save.disabled = values.length === enabled.length && values.every(id => enabled.includes(id));
  notice.textContent = "";
}

login.onsubmit = async event => {
  event.preventDefault();
  const submit = login.querySelector("button");
  submit.disabled = true;
  notice.textContent = "";
  try {
    const bytes = new TextEncoder().encode(username.value + ":" + password.value);
    const credentials = "Basic " + btoa(String.fromCharCode(...bytes));
    const response = await fetch("/registration", {headers: {Authorization: credentials}});
    if (response.status === 401) {
      notice.textContent = "Invalid username or password.";
      return;
    }
    if (!response.ok) throw new Error();
    const data = await response.json();
    authorization = credentials;
    enabled = data.enabled;
    methods.replaceChildren();
    for (const method of data.available) {
      const row = document.createElement("label");
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      checkbox.value = method.id;
      checkbox.checked = enabled.includes(method.id);
      row.append(checkbox, " ", method.label);
      methods.append(row, document.createElement("br"));
    }
    login.reset();
    login.hidden = true;
    registration.hidden = false;
    update();
  } catch {
    notice.textContent = "Could not load settings. Try again.";
  } finally {
    submit.disabled = false;
  }
};

logout.onclick = () => {
  authorization = undefined;
  registration.hidden = true;
  login.hidden = false;
  notice.textContent = "";
  username.focus();
};
methods.onchange = update;
registration.onsubmit = async event => {
  event.preventDefault();
  const values = selected();
  const options = registration.querySelector("fieldset");
  options.disabled = save.disabled = true;
  notice.textContent = "Saving…";
  try {
    const response = await fetch("/registration", {
      method: "PUT",
      headers: {Authorization: authorization, "Content-Type": "application/json"},
      body: JSON.stringify(values)
    });
    if (response.status === 401) {
      logout.onclick();
      notice.textContent = "Sign in again.";
      return;
    }
    if (!response.ok) throw new Error();
    enabled = values;
    update();
    notice.textContent = "Saved.";
  } catch {
    save.disabled = false;
    notice.textContent = "Could not confirm changes. Try again.";
  } finally {
    options.disabled = false;
  }
};
