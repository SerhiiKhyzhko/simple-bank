CREATE TABLE "users" (
  "username" varchar PRIMARY KEY,
  "hashed_password" varchar NOT NULL,
  "changed_password" timestamptz NOT NULL DEFAULT '0001-01-01 00:00:00Z',
  "full_name" varchar NOT NULL,
  "email" varchar NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

ALTER TABLE "accounts" ADD FOREIGN KEY ("owner") REFERENCES "users" ("username") DEFERRABLE INITIALLY IMMEDIATE;

CREATE UNIQUE INDEX "owner_currency_idx" ON "accounts" ("owner", "currency");