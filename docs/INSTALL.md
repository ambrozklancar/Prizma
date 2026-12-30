# Installation guide

One Docker Compose project runs the interface, the API, MySQL, a daily backup and, if you want
it, a Cloudflare Tunnel. The database cannot be reached from your network or the internet.

## Install

1. Copy the project to the server, with `git clone` or as a ZIP file from GitHub.
2. Copy `.env.example` to `.env` and replace every `CHANGE-ME` value. Never publish `.env`.
   - `INITIAL_ADMIN_USERNAME` and `INITIAL_ADMIN_PASSWORD` are the sign-in of the first user,
     who is also the administrator.
   - `DEFAULT_LANGUAGE` is `ENG` or `SLO` (Slovenian). It sets the language of the sign-in
     page and of the first user, with the names of their accounts and categories. Users you
     add later start in your language.
   - `PUID` and `PGID` are the owner of the project folder. The commands `id -u` and `id -g`
     print them.
   - `HTTP_PORT` is the port in your home network. Change it if 8088 is taken.
3. Start Prizma in the project folder:

   ```bash
   docker compose up -d --build
   ```

4. Check it with `docker compose ps`. After a few minutes `mysql`, `backend` and `backup` are
   *healthy* and `frontend` is *running*.
5. Open `http://SERVER-IP:8088` and sign in.

Then enter your current balances under **Accounts → Reconcile balance**.

The database name, user and passwords, and the sign-in and language of the first user, apply
only to the first start with an empty database. Changing them in `.env` later has no effect on
the existing data.

## If it does not start

```bash
docker compose ps
docker compose logs --tail 50 backend
```

- **A wrong value in `.env`:** the backend log names it. These messages are in Slovenian.
- **`port is already allocated`:** choose another `HTTP_PORT` and run `docker compose up -d`.
- **Bank documents cannot be saved:** the `bank-documents` folder must belong to `PUID` and
  `PGID`.

## Access from the internet

Do not open ports on your router. Use a Cloudflare Tunnel, which also encrypts the connection:

1. Add your domain to Cloudflare.
2. In Cloudflare Zero Trust create a tunnel for Docker. Copy its token to
   `CLOUDFLARE_TUNNEL_TOKEN` in `.env` and set `CLOUDFLARE_TUNNEL=1`.
3. Give the tunnel a public address, such as `prizma.example.com`, that points to
   `http://frontend:80`.
4. Run `docker compose up -d`.

You can add Cloudflare Access in front of the address for more protection. If you use Apple
Shortcuts, exclude the path `/api/shortcut/transactions` from it.

## Users and passwords

The administrator adds and removes users under **Profile → Users** and can set a new password
for them. Everyone changes their own password under **Profile → Change password**.

If the administrator forgets the password, run this on the server with the right username. It
prints a new random password and signs the user out everywhere:

```bash
docker compose exec backend /prizma-api reset-password admin
```

`GUEST_ENABLED=true` adds a **Continue as guest** button with made-up data to the sign-in page.
The names in that data are in Slovenian.

## Backups

A compressed copy of the database is saved to `backups` every day and kept for
`BACKUP_KEEP_DAYS` days. If the last copy is missing, the `backup` service is *unhealthy* and
`docker compose logs backup` shows why.

The copies are on the same disk as the database. **Copy `backups`, `bank-documents` and `.env`
to another disk or to encrypted remote storage regularly.**

Make an extra copy now:

```bash
docker compose exec backup bash /backup.sh now
```

Restoring replaces the current data, so make an extra copy first:

```bash
docker compose stop backend
gunzip -c backups/prizma-YYYY-MM-DD.sql.gz | docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u"$MYSQL_USER" --default-character-set=utf8mb4 "$MYSQL_DATABASE"'
docker compose start backend
```

## Update

1. Read [CHANGELOG.md](../CHANGELOG.md) and make an extra copy of the database.
2. Get the new version and start it:

   ```bash
   git pull
   docker compose up -d --build --remove-orphans
   ```

   Without Git, delete the `backend` and `frontend` folders and copy the new files over the
   project. Keep `.env`, `backups` and `bank-documents`.

Do not rename the project folder, because the name of the database volume depends on it.

**Never run `docker compose down -v`. The `-v` option deletes the database.**
