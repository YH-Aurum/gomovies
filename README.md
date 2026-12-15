# gomovies

En enkel filmlista (REST-API) som används för att lära sig CI/CD i kursen Cloud Native Computing.
Det följer upplägget som kursens exempel *gohockey*: Go, Gin, GORM och SQLite/MySQL.

## Kom igång

```bash
go mod tidy   # första gången: hämtar beroenden och skapar go.sum
make run      # http://localhost:8080
```

Testa sedan anropen i `calls.rest`.

## Endpoints

| Metod | Sökväg | |
|---|---|---|
| GET | `/healthz` | appen lever |
| GET | `/api/movies` | alla filmer |
| GET | `/api/movies/:id` | en film |
| POST | `/api/movies` | ny film |
| PUT | `/api/movies/:id` | uppdatera |
| DELETE | `/api/movies/:id` | ta bort |

## CI/CD

`.github/workflows/test-and-build.yml` kör vid push till main: test → bygg image → push till Docker Hub.
Kräver secrets `DOCKERHUB_USERNAME` och `DOCKERHUB_TOKEN` i repot.
