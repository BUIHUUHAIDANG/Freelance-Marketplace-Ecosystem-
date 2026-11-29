# Freelance Marketplace Ecosystem (Mini-Upwork)

An API platform that connects companies and hiring managers with freelancers. The system models user accounts, freelancer and hiring-manager profiles, companies, jobs, skills, applications, and role-based access.

## 1. Project Information

| Item              | Information                                                                                                        |
| ----------------- | ------------------------------------------------------------------------------------------------------------------ |
| Project title     | Freelance Marketplace Ecosystem (Mini-Upwork)                                                                      |
| Team name         | **chậm mà chắc**                                                                                          |
| Course            | **Databases (INT1313_CLC)**                                                                                  |
| Class             | **E24CQCE02-N**                                                                                              |
| Source repository | [BUIHUUHAIDANG/Freelance-Marketplace-Ecosystem-](https://github.com/BUIHUUHAIDANG/Freelance-Marketplace-Ecosystem-) |

### Team Members

| Full name             | Student ID | Student email                     |
| --------------------- | ---------- | --------------------------------- |
| Bùi Hữu Hải Đăng | n24dece058 | n24dece058@student.ptithcm.edu.vn |
| Vũ Anh Khoa          | n24dece078 | n24dece078@student.ptithcm.edu.vn |
| Lê Trần Hoàng Minh | n24dece082 | n24dece082@student.ptithcm.edu.vn |

## 2. Objectives and Scope

The system provides:

- User registration, login, and JWT authentication.
- Account, freelancer, and hiring-manager profile management.
- Association of hiring managers with companies.
- Job creation, listing, editing, and deletion.
- Freelancer applications and proposals.
- Hiring-manager, freelancer, and administrator authorization.
- Public company and job browsing.

The detailed project report is [`docs/Freelance Marketplace Ecosystem Report.pdf`](<./docs/Freelance%20Marketplace%20Ecosystem%20Report.pdf>). It covers project requirements, conceptual design, relational mapping, normalization, the data dictionary, SQL scripts, advanced queries, testing, and access control.

## 3. Technology Stack

- **Language:** Go
- **Web framework:** Gin
- **Database:** MySQL 8
- **Authentication:** JWT HS256
- **Password hashing:** bcrypt
- **API documentation:** Swagger/OpenAPI with Swaggo
- **Deployment:** Docker and Docker Compose
- **Testing:** Go tests for controllers, middleware, and routes

## 4. Repository Structure

| Path                                                                                                            | Description                                        |
| --------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| [`cmd/server/`](./cmd/server/)                                                                                 | HTTP server entry point                            |
| [`internal/config/`](./internal/config/)                                                                       | Environment variables and MySQL connection         |
| [`internal/controller/`](./internal/controller/)                                                               | Authentication, user, company, and job handlers    |
| [`internal/middleware/`](./internal/middleware/)                                                               | JWT, CORS, and role authorization                  |
| [`internal/model/`](./internal/model/)                                                                         | Request and response models                        |
| [`internal/routes/`](./internal/routes/)                                                                       | HTTP route registration                            |
| [`internal/utils/`](./internal/utils/)                                                                         | JWT creation and validation                        |
| [`internal/swagger/`](./internal/swagger/)                                                                     | Swagger configuration and generated documentation  |
| [`scripts/database.sql`](./scripts/database.sql)                                                               | DDL for the `freelance_platform` schema          |
| [`scripts/backup.sql`](./scripts/backup.sql)                                                                   | Sample MySQL dataset/dump for `freelancermarket` |
| [`scripts/definers.sql`](./scripts/definers.sql)                                                               | Example MySQL user grants                          |
| [`docs/Freelance Marketplace Ecosystem Report.pdf`](<./docs/Freelance%20Marketplace%20Ecosystem%20Report.pdf>) | Detailed project report                            |
| [`docs/*.drawio.png`](./docs/)                                                                                 | Conceptual, relational, and system diagrams        |

## 5. Database Design

The database is organized into the following areas:

- Accounts and profiles: `user_account`, `freelancer`, `hire_manager`, `company`.
- Catalogs: `complexity`, `expected_duration`, `payment_type`, `skill`, `status_catalog`.
- Jobs: `job`, `job_skill_required`, `proposal`.
- Freelancer qualifications: `has_skill`, `certification`, `portfolio`, `experience`, `education`.

Design diagrams:

- [Conceptual diagram](./docs/conceptual_freelance_market2.0.drawio.png)
- [Relational schema diagram](./docs/relational_schema_diagram2.0.drawio.png)
- [System diagram](./docs/FreelanceMarket4.0.drawio.png)

## 6. Prerequisites

Choose either Docker Compose or a local installation.

### Docker Compose

- Docker Engine
- Docker Compose

### Local Installation

- Go 1.26 or later
- MySQL 8 or later
- Git
- A MySQL client or database management tool

## 7. Installation

### 7.1. Clone the Repository

```bash
git clone https://github.com/BUIHUUHAIDANG/Freelance-Marketplace-Ecosystem-.git
cd Freelance-Marketplace-Ecosystem-
```

### 7.2. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Example configuration:

```dotenv
PORT=8085
MYSQL_HOST_PORT=3307
DB_ROOT_PASSWORD=freelance_dev_password
SECRET_KEY=replace-with-your-local-secret
TOKEN_LIFESPAN=24
ADMIN_USER_IDS=
```

| Variable             | Required    | Description                                              |
| -------------------- | ----------- | -------------------------------------------------------- |
| `PORT`             | Yes         | HTTP API port                                            |
| `MYSQL_DSN`        | Local only  | MySQL connection string                                  |
| `MYSQL_HOST_PORT`  | Docker only | MySQL host port; defaults to `3307`                    |
| `DB_ROOT_PASSWORD` | Docker only | MySQL root password for the container                    |
| `SECRET_KEY`       | Yes         | Secret used to sign and validate JWTs                    |
| `TOKEN_LIFESPAN`   | Yes         | JWT lifetime in hours                                    |
| `ADMIN_USER_IDS`   | No          | Comma-separated administrator `user_account.id` values |

Never commit `.env` or production credentials.

### 7.3. Option A: Run with Docker Compose

Create `.env` from `.env.example`, then start the services:

```bash
docker compose up --build
```

Docker Compose creates a `freelancermarket` MySQL database, loads `scripts/definers.sql` and `scripts/backup.sql`, exposes MySQL on host port `3307`, and exposes the API on port `8085`.

Check the API:

```bash
curl http://localhost:8085/health
```

Stop the services:

```bash
docker compose down
```

Stop the services and delete the database volume:

```bash
docker compose down -v
docker compose up --build
```

### 7.4. Option B: Run MySQL and Go Locally

Create the database and tables:

```bash
mysql -u root -p < scripts/database.sql
```

This creates the `freelance_platform` database. Add `MYSQL_DSN` to `.env`:

```dotenv
PORT=8085
MYSQL_DSN=root:your_password@tcp(127.0.0.1:3306)/freelance_platform?parseTime=true&charset=utf8mb4
SECRET_KEY=replace-with-a-long-random-secret
TOKEN_LIFESPAN=24
ADMIN_USER_IDS=
```

Generate a strong secret:

```bash
openssl rand -hex 32
```

Download dependencies and start the API:

```bash
go mod download
go run ./cmd/server
```

Initialize the minimum catalog data before creating jobs:

```sql
USE freelance_platform;

INSERT IGNORE INTO complexity (complexity_type) VALUES ('Intermediate');
INSERT IGNORE INTO expected_duration (duration_text) VALUES ('1 month');
INSERT IGNORE INTO payment_type (type_name) VALUES ('Fixed price');
INSERT IGNORE INTO skill (skill_name) VALUES ('Web Development');
INSERT IGNORE INTO status_catalog (status_name) VALUES ('Pending');
```

Minimum catalog initialization means inserting the reference values required by job and proposal records. The `id` values in API requests must match existing database records.

## 8. Running and Testing

Run all tests:

```bash
go test ./...
```

Run tests for a specific package:

```bash
go test ./internal/controller
go test ./internal/middleware
go test ./internal/routes
```

Check server health:

```bash
curl http://localhost:8085/health
```

Expected response:

```json
{"message":"Server is running"}
```

## 9. API Operation

### 9.1. Authentication

| Method | Endpoint           | Access | Purpose                        |
| ------ | ------------------ | ------ | ------------------------------ |
| POST   | `/auth/register` | Public | Create an account              |
| POST   | `/auth/login`    | Public | Authenticate and receive a JWT |
| GET    | `/health`        | Public | Check server status            |
| GET    | `/companies`     | Public | List companies                 |

Registration:

```bash
curl -X POST http://localhost:8085/auth/register \
  -H 'Content-Type: application/json' \
  -d '{
    "email":"freelancer@example.com",
    "password_hash":"change-this-password",
    "first_name":"Alex",
    "last_name":"Freelancer"
  }'
```

Login:

```bash
curl -X POST http://localhost:8085/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email":"freelancer@example.com",
    "password_hash":"change-this-password"
  }'
```

The login response contains:

```json
{"token":"Bearer <JWT>"}
```

Send the complete token in protected requests:

```http
Authorization: Bearer <JWT>
```

### 9.2. User Profiles

These endpoints require JWT authentication. The user ID is read from the token.

| Method | Endpoint                         | Purpose                         |
| ------ | -------------------------------- | ------------------------------- |
| GET    | `/user/me`                     | View account profile            |
| PUT    | `/user/me`                     | Update name                     |
| DELETE | `/user/me`                     | Delete account                  |
| POST   | `/user/me/register_freelancer` | Create a freelancer profile     |
| POST   | `/user/me/register_hirer`      | Create a hiring-manager profile |
| GET    | `/user/me/freelancer`          | View freelancer profile         |
| GET    | `/user/me/hirer`               | View hiring-manager profile     |

Example:

```bash
curl http://localhost:8085/user/me \
  -H 'Authorization: Bearer <JWT>'

curl -X POST http://localhost:8085/user/me/register_freelancer \
  -H 'Authorization: Bearer <JWT>' \
  -H 'Content-Type: application/json' \
  -d '{"location":"Ho Chi Minh City","overview":"Backend developer"}'
```

### 9.3. Jobs and Applications

| Method | Endpoint                 | Access                         | Purpose           |
| ------ | ------------------------ | ------------------------------ | ----------------- |
| GET    | `/job?page=1&limit=10` | Public                         | List jobs         |
| GET    | `/job/:jobid`          | Public                         | View a job        |
| POST   | `/job`                 | Hiring manager or admin        | Create a job      |
| PUT    | `/job/:jobid`          | Job owner or admin             | Update a job      |
| DELETE | `/job/:jobid`          | Job owner or admin             | Delete a job      |
| POST   | `/job/:jobid/apply`    | Freelancer or applicable admin | Submit a proposal |

Create a job:

```bash
curl -X POST http://localhost:8085/job \
  -H 'Authorization: Bearer <JWT>' \
  -H 'Content-Type: application/json' \
  -d '{
    "hire_manager_id":1,
    "duration_id":1,
    "complexity_id":1,
    "description":"Build a responsive landing page",
    "main_skill_id":1,
    "payment_type_id":1,
    "payment_amount":500,
    "title":"Frontend developer needed",
    "required_skill_ids":[1,2,3]
  }'
```

Apply for a job:

```bash
curl -X POST http://localhost:8085/job/1/apply \
  -H 'Authorization: Bearer <JWT>' \
  -H 'Content-Type: application/json' \
  -d '{
    "payment_type_id":1,
    "payment_amount":500,
    "freelancer_comment":"I have experience delivering similar projects."
  }'
```

## 10. Swagger

After starting the server, open:

- Swagger UI: [http://localhost:8085/swagger/index.html](http://localhost:8085/swagger/index.html)
- Swagger JSON: [http://localhost:8085/swagger/doc.json](http://localhost:8085/swagger/doc.json)

Select **Authorize**, then enter:

```text
Bearer <JWT>
```

Regenerate Swagger documentation after changing annotations:

```bash
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init \
  -g cmd/server/main.go \
  -o internal/swagger/docs \
  --parseInternal \
  --parseDependency
```

## 11. Build and Deployment

### 11.1. Build a Binary

```bash
go build -o bin/freelance-market ./cmd/server
```

Run it:

```bash
./bin/freelance-market
```

The server loads `.env` from its working directory. Alternatively, provide `MYSQL_DSN`, `SECRET_KEY`, `TOKEN_LIFESPAN`, and `PORT` as operating-system environment variables.

### 11.2. Docker Deployment

```bash
docker compose up -d --build
docker compose ps
docker compose logs -f api
docker compose logs -f db
```

## 12. Backup and Restore

Create a local MySQL backup:

```bash
mysqldump -u root -p --databases freelance_platform > backup.sql
```

Restore it:

```bash
mysql -u root -p < backup.sql
```

For Docker:

```bash
docker compose exec db mysqldump -u root -p freelancermarket > backup.sql
```

The repository's [`scripts/backup.sql`](./scripts/backup.sql) is a sample dataset/dump and should not replace a managed production backup process.

## 13. Documentation and Data

- [Detailed project report](<./docs/Freelance%20Marketplace%20Ecosystem%20Report.pdf>)
- [Database schema](./scripts/database.sql)
- [Sample database dataset/dump](./scripts/backup.sql)
- [Conceptual diagram](./docs/conceptual_freelance_market2.0.drawio.png)
- [Relational schema diagram](./docs/relational_schema_diagram2.0.drawio.png)
- [System diagram](./docs/FreelanceMarket4.0.drawio.png)

## 14. Troubleshooting

### Cannot connect to MySQL

- Confirm MySQL is running.
- Verify the database name in `MYSQL_DSN`.
- Verify username, password, and access rights.
- For Docker, run `docker compose ps` and `docker compose logs db`.

### `SECRET_KEY is required`

Set `SECRET_KEY` in `.env` or as an operating-system environment variable, then restart the server.

### `TOKEN_LIFESPAN must be a positive number`

Set `TOKEN_LIFESPAN` to a positive integer, such as `24`.

### `ADMIN_USER_IDS must be a comma-separated list`

Use positive integer user IDs separated by commas, for example `1,5,12`. Leave it empty if no configured administrators are needed.
