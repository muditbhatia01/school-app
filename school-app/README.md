# School App — Go + MySQL

A Go 1.22+ school student management application following Tutorial Sections 12 and 13:
relational database design, student CRUD, login sessions, admin/staff roles, JSON API,
CSRF protection, login rate limiting, idle session expiry, security headers, request-size
limits and server timeouts.

## Requirements
- Go 1.22 or newer
- MySQL/MariaDB (XAMPP is suitable)
- Git

## 1. Database setup
1. Start MySQL in XAMPP and open phpMyAdmin.
2. Select the **SQL** tab and import/run `schema.sql`.
3. The script is intentionally non-destructive: it creates missing tables and inserts
   sample data without truncating existing student records.
4. Important: this starter schema assumes `students` is either absent or already has the
   `id`, `nim`, `name`, and `major_id` columns. If you have an older `students` table
   from the previous tutorial with a text `major` column, do not run this script expecting
   it to migrate that table automatically. Back up the database and apply the Session 12
   migration (create `majors`, map existing majors, replace `major` with `major_id`, then
   add the foreign key) before starting the app.

Default local DSN:
`root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=True`

If your MySQL credentials differ, set `DB_DSN` before running the app.

## 2. Install dependencies and create the admin
From the project root:

```bash
go mod tidy
go run ./cmd/seedadmin
```

The seed command creates `admin` / `admin123` with a bcrypt hash. It is safe to run again
if the account already exists (MySQL will reject the duplicate username). Change the
default password before using this beyond a local classroom exercise.

## 3. Run
```bash
go run .
```
Open http://localhost:8080 and log in with `admin` / `admin123`.

## Features
- Student list uses a JOIN to show the related major name.
- Add/edit student forms load majors dynamically from the `majors` table.
- Parameterized SQL queries and server-side validation.
- Admin/staff roles; only admins can delete students and manage users.
- bcrypt password hashing and server-side in-memory sessions.
- CSRF tokens for state-changing HTML forms and API requests.
- POST-only logout and delete routes.
- JSON endpoints: `/api/login`, `/api/me`, `/api/logout`, `/api/majors`,
  `/api/students`, `/api/students/{id}`.
- API uses meaningful HTTP statuses and strict JSON decoding.
- Five failed login attempts per IP per minute; sixth attempt is rate-limited.
- 30-minute idle session expiry.
- Security headers, 1 MB request-body limit, and HTTP server timeouts.
- API Demo page uses `fetch` and `textContent` to render untrusted values safely.

## API quick test
Use curl or Postman. First obtain a cookie and CSRF token:

```bash
curl -i -c cookies.txt -H "Content-Type: application/json" \
  -d "{\"username\":\"admin\",\"password\":\"admin123\"}" \
  http://localhost:8080/api/login
```

Copy `csrf_token` from the response, then:

```bash
curl -i -b cookies.txt -H "X-CSRF-Token: PASTE_TOKEN_HERE" \
  http://localhost:8080/api/students
```

Create a student:

```bash
curl -i -b cookies.txt -H "Content-Type: application/json" \
  -H "X-CSRF-Token: PASTE_TOKEN_HERE" \
  -d "{\"nim\":\"2301099\",\"name\":\"Example Student\",\"major_id\":1}" \
  http://localhost:8080/api/students
```

## Security note
Sessions and login-rate-limit counters are stored in memory for this tutorial, so a server
restart clears them. For HTTPS deployment, set `SECURE_COOKIES=1`. Do not deploy with the
tutorial's default admin password or without HTTPS.
