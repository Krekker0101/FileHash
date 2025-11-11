## Image and Excel Service (Go)

Endpoints:
- POST `/upload` (multipart/form-data): fields: `file` (png/jpg/jpeg), optional `user_id`. Encrypts with AES-256-GCM, stores encrypted file, returns `{file_id, token}` where token (HS256) contains base64 key and file_id.
- GET `/image/{file_id}` with `Authorization: Bearer <token>`: Decrypts and streams the original image.
- POST `/json-to-excel` (application/json): Accepts JSON of arrays by keys; generates Excel under `uploads/<Месяц Год>/excel_dynamic_<ts>.xlsx`.

Security:
- AES-256 keys are unique per upload and never stored; only in JWT payload.
- HS256 secret from env `JWT_SECRET`, exp enforced by `JWT_TTL` (default 15m).
- File paths normalized; no directory traversal via controlled relative paths.

Config (env):
- `APP_ENV` (development|production), `HOST`, `PORT`, `UPLOADS_DIR`, `DB_PATH`, `JWT_SECRET` (required), `JWT_TTL` (e.g. `15m`), `MAX_UPLOAD_MB` (default 20).

Run:
```bash
make run
# or
PORT=8080 JWT_SECRET=supersecret go run ./cmd/server
```

Build Docker:
```bash
docker build -t image-excel-service .
docker run -p 8080:8080 -e JWT_SECRET=supersecret image-excel-service
```

Logs: structured with zap. SQLite metadata at `data/app.db`. SQL migrations run on startup from `migrations/`.


