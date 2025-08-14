-- Adminer 5.3.0 PostgreSQL 17.5 dump

CREATE TABLE "public"."sessions" (
    "id" uuid NOT NULL,
    "user_id" uuid NOT NULL,
    "ip_address" character varying NOT NULL,
    CONSTRAINT "sessions_id" PRIMARY KEY ("id")
)
WITH (oids = false);


CREATE TABLE "public"."users" (
    "id" uuid NOT NULL,
    "username" character varying NOT NULL,
    "password" character varying NOT NULL,
    CONSTRAINT "users_id" PRIMARY KEY ("id")
)
WITH (oids = false);


-- 2025-07-29 15:26:57 UTC
