# 7pay – Online procesiranje kartičnih transakcija

Sustav za iniciranje i procesiranje online kartičnih transakcija. Projekt se razvija s tvrtkom 7pay u sklopu kolegija Analiza i razvoj programa na Fakultetu organizacije i informatike, ak. god. 2026./2027.

Sustav se sastoji od Android aplikacije i backend servisa u Go-u.

## Struktura repozitorija

```
android/                       Android aplikacija (Kotlin)
  app/                         UI sloj
  core/                        Data sloj
  card-input/                  Načini unosa kartice pri naplati
    api/                       Sučelje koje realizira svaki način unosa
    ui/                        Zajednička forma kartice
    manual/                    Ručni unos kartice
    camera/                    Skeniranje kartice kamerom
backend/                       Backend (Go)
  services/
    account/                   Account management service
    catalogue/                 Catalogue management service
    transaction/               Transaction management service
    bank-communication/        Bank communication service
    bank-simulator/            Bank simulator service
  libs/
    auth/                      Izdavanje i provjera JWT tokena, zajedničko servisima
    h2h/                       H2H (ISO 8583) poruke za Banku 1
  docker/                      Init skripte baze
  Dockerfile                   Image za svaki Go servis
  compose.yaml                 Baza i servisi u Dockeru
  .env.example                 Predložak za backend/.env
.github/
  workflows/ci.yml             CI za Go servise i Android
  pull_request_template.md     Predložak PR-a
README.md
```

## Servisi

| Servis | Zadatak |
|---|---|
| account | Korisnički računi, prijava i uloge (trgovac, admin) |
| catalogue | Artikli (dodavanje, brisanje i dohvat) i košarica |
| transaction | Zaprimanje transakcija, prepoznavanje banke i routanje, spremanje i dohvat transakcija |
| bank-communication | Komunikacija s bankom: Banka 1 preko ISO8583 socketa, Banka 2 preko HTTP API-ja |
| bank-simulator | Simulator banke koji odobrava ili odbija transakcije |
