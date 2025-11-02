# library-notification-service

## Running

Run on a running Docker daemon with:
```bash
docker compose up
```

Add .env file in project root with content and replace on your needs:
```env
# Application configs
HTTP_PORT=:8285
AMQP_URL=amqp://guest:guest@localhost:5673/

# Smtp
# replace with your email
SMTP_USER=test.email@gmail.com
# replace with your app password, see more https://support.google.com/accounts/answer/185833 for gmail
SMTP_PASSWORD="aaaa bbbb cccc dddd"
```
or use environment variables directly.

Start the app