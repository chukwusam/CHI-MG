# CHIMG Clinic Website (Go + SQLite)

A CHIMG clinic website (Home, Services, About, Contact, Appointments) with appointment submissions saved to SQLite.

## Pages
- `index.html` — Home
- `services.html` — Services
- `about.html` — About
- `contact.html` — Contact
- `appointments.html` — Appointment booking (saves to SQLite)

## Tech
- Frontend: HTML, CSS, vanilla JavaScript
- Backend: Go (`net/http`)
- Database: SQLite (`modernc.org/sqlite`, pure Go driver)

## Run locally
1. Install Go (1.22+ recommended).
2. From this folder, install/tidy dependencies and start the server:

```bash
go mod tidy
go run .
```

3. Open:

http://127.0.0.1:8000

## Appointment storage
Appointment form submissions are sent to `POST /api/appointments` and saved in:

- `appointments.db` (SQLite database, created automatically)

Table: `appointments`

Saved fields include name, phone, email, DOB, service, location, preferred date/time, visit type, message, submission timestamp, and client IP.

## Quick check (after submitting a form)
You can inspect saved rows with:

```bash
sqlite3 appointments.db "SELECT id, full_name, service, preferred_date, preferred_time, submitted_at FROM appointments ORDER BY id DESC;"
```

(Or use any SQLite viewer.)

## Notes
- Images are loaded from Unsplash (royalty-free).
- The contact form is a front-end demo (no backend storage). The appointment form is persisted to SQLite.



