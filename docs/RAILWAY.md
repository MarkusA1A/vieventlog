# Betrieb auf Railway (Fork, nur lesend)

Branch `railway`, Basis `v0.0.236`. Build über das vorhandene `Dockerfile` (`-tags nokeyring`).

## Service
- Region EU West
- Volume auf `/config`
- Domain auf Port `5000`

## Variablen

| Variable | Hinweis |
|---|---|
| `VICARE_EMAIL` | E-Mail des ViCare-Kontos |
| `VICARE_PASSWORD` | in Railway versiegeln |
| `VICARE_CLIENT_ID` | API-Client aus dem Developer Portal |
| `VICARE_ACCOUNT_NAME` | Anzeigename |
| `BASIC_AUTH_USER` | beide `BASIC_AUTH_*` setzen, sonst ist die Oberfläche offen |
| `BASIC_AUTH_PASSWORD` | in Railway versiegeln |
| `BIND_ADDRESS` | `0.0.0.0:5000` |
| `TZ` | `Europe/Vienna` |
| `RAILWAY_RUN_UID` | `0` (Volume gehört root) |

## ViCare-Passwort
Für das Konto, dessen E-Mail `VICARE_EMAIL` entspricht (Groß-/Kleinschreibung egal):
- `accounts.json` enthält ein leeres Passwort.
- Beim Laden gilt immer `VICARE_PASSWORD`; eine Eingabe in der Weboberfläche wird nicht gespeichert.
- Fehlt die Variable, steht im Log: `Konto … hat kein Passwort: Variable VICARE_PASSWORD prüfen`. Es geht dann keine Anmeldung an Viessmann; jeder Versuch meldet lokal `VICARE_EMAIL und VICARE_PASSWORD prüfen`.
- Weitere, in der Oberfläche angelegte Konten werden wie im Original mit Passwort gespeichert.

Andere Geheimnisse (MCP-Token, API-Schlüssel) liegen wie im Original in `accounts.json`.

## Nur lesend
- MCP aktivieren, Schreib-Tools ausgeschaltet lassen
- Keine Skripte anlegen, nichts an der Anlage über die Oberfläche ändern, `/api/test-request` nicht verwenden

## Update
1. Neuen Upstream-Tag in `railway` mergen.
2. Push; der Workflow `Test` muss grün sein (läuft auch mit `-tags nokeyring`).
3. Erst dann deployen.
