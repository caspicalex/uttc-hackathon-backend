# Seed data

Apply the schema migrations first, then run these files in order against the
intended MySQL database:

1. `user_seed.sql`
2. `product_seed.sql`
3. `purchase_seed.sql`
4. `message_seed.sql`

For example, from the backend directory:

```bash
mysql --host="$MYSQL_HOST" --port="$MYSQL_PORT" \
  --user="$MYSQL_USER" --password "$MYSQL_DATABASE" \
  < testdata/user_seed.sql
```

Run the same command for each file in order. The inserts are repeatable and do
not automatically run during application startup or deployment.

These are demo fixtures for isolated development and verification databases.
The seeded buyer and seller accounts both use the password `password`. Before
using this data in production, replace the demo users, password hashes, item
content, and messages with data approved for that environment. Never apply the
default demo credentials to a production database.
