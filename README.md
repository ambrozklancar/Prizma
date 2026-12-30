# Prizma

Personal finance you host yourself. Prizma runs on a home server or NAS with Docker, keeps
all data in your own database and works well on a phone. The interface is available in
English and Slovenian.

[Slovensko](#slovensko)

> Make a backup before every update.

![Overview with income, expenses, balance and recent transactions](docs/images/overview.webp)

<p>
  <img src="docs/images/spending.webp" width="49%" alt="Spending by category">
  <img src="docs/images/investments.webp" width="49%" alt="Investments by instrument">
</p>

<p align="center">
  <img src="docs/images/phone-overview.webp" width="30%" alt="Overview on a phone">
  <img src="docs/images/phone-transactions.webp" width="30%" alt="Transactions on a phone">
  <img src="docs/images/phone-add.webp" width="30%" alt="Adding a transaction on a phone">
</p>

The data in the screenshots is made up.

## Features

- Monthly and yearly overview, income and expense charts, net worth over time
- Spending by category, shop and venue, compared with your six-month average
- Transactions with search, filters, shared expenses and splitting into several categories
- Accounts with balance reconciliation and transfers between them
- Investments by instrument and source, with a long-term projection
- Monthly income, expenses and saving plans that create transactions automatically
- Debts, in both directions
- CSV import and export
- Adding transactions from your iPhone with [Apple Shortcuts](docs/SHORTCUTS.md)
- Several users with separate data, and an optional read-only demo for guests
- Daily database backup

Some parts are made for Slovenia: fuel prices from GOV.SI and import of OTP bank statements
(PDF, administrator only).

## Quick start

You need a server with Docker and Docker Compose v2.

```bash
git clone https://github.com/ambrozklancar/prizma.git
cd prizma
cp .env.example .env
```

Open `.env` and replace every `CHANGE-ME` value. Then start Prizma:

```bash
docker compose up -d --build
```

Open `http://SERVER-IP:8088` and sign in with the username and password from `.env`. The
database, its user and all tables are created for you. The first start can take a few minutes.

`DEFAULT_LANGUAGE` in `.env` sets the starting language, `ENG` or `SLO`. Everyone can change
their own later under **Profile → App language**.

Port 8088 is not encrypted, so use it only in your home network. For access from anywhere
else, and for updates, backups and lost passwords, see the
[installation guide](docs/INSTALL.md).

## Development

You need Go (the version is in `backend/go.mod`) and Node.js 24.

```bash
cd backend
go run .
```

```bash
cd frontend
npm install
npm run dev
```

The interface is at `http://localhost:5173`. Without `DATABASE_DSN` the backend stores data in
JSON files in `backend/data` and **has no sign-in**, so it listens only on your computer.

| Backend variable | Meaning |
|---|---|
| `DATABASE_DSN` | MySQL connection, e.g. `prizma:password@tcp(127.0.0.1:3306)/prizma?parseTime=true&charset=utf8mb4&loc=UTC` |
| `INITIAL_ADMIN_USERNAME` | Username of the first user, who is the administrator. Default `admin`. |
| `INITIAL_ADMIN_PASSWORD` | Password of the first user, at least 10 characters. |
| `DEFAULT_LANGUAGE` | Language of the sign-in page, the first user and the guest demo: `SLO` (default) or `ENG`. |
| `GUEST_ENABLED` | `false` turns off the guest demo. |
| `LISTEN_ADDR` | Default `:8080`, without MySQL `127.0.0.1:8080`. |
| `BANK_ARCHIVE_ROOT` | Folder for imported bank documents. |

Run the checks before you send a change:

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm test && npm run build
```

Tests that need a database run only when `TEST_MYSQL_DSN` is set. They **delete all tables**,
so point it at a separate empty database.

```text
backend/    Go API; the database schema is in backend/migrations
frontend/   Vue interface: src/pages, src/store, src/components
deploy/     backup script
```

The backend keeps a working copy of the data in memory. Run only one instance, and do not
change the database by hand while it is running.

## Slovensko

Prizma je aplikacija za osebne finance, ki teče na tvojem domačem strežniku ali NAS-u.
Vmesnik je v slovenščini in angleščini.

1. Prenesi projekt na strežnik in kopiraj `.env.example` v `.env`.
2. V `.env` zamenjaj vse vrednosti `CHANGE-ME`. `INITIAL_ADMIN_USERNAME` in
   `INITIAL_ADMIN_PASSWORD` sta prijava prvega uporabnika, ki je tudi skrbnik. Za začetek v
   slovenščini nastavi `DEFAULT_LANGUAGE=SLO`.
3. V mapi projekta zaženi `docker compose up -d --build`. Baza se ustvari sama, prvi zagon
   lahko traja nekaj minut.
4. Odpri `http://IP-STREŽNIKA:8088` in se prijavi.

Povezava na vratih 8088 ni šifrirana, zato jo uporabljaj samo v domačem omrežju. Dostop od
drugod, posodobitve in varnostne kopije so opisani v [navodilih](docs/INSTALL.md) (v angleščini).

## License

Copyright (C) 2026 ambrozklancar

Prizma is free software under the [GNU Affero General Public License v3.0](LICENSE). You may
use, change and share it. If you offer a changed version to others, also as a web service,
you must publish its source code under the same license. It comes without any warranty.

The Figtree font has its own license, the
[SIL Open Font License](frontend/src/assets/fonts/OFL.txt).
