CREATE TABLE IF NOT EXISTS public.users (
	id uuid NOT NULL,
	order_no bigserial,
	username text NULL,
	"password" text NULL,
	email text NULL,
	first_name text NULL,
	middle_name text NULL,
	last_name text NULL,
	is_deleted bool NULL,
	ins_at text NULL,
	ins_by int8 NULL,
	upd_at text NULL,
	upd_by int8 NULL,
	CONSTRAINT uni_users_email UNIQUE (email),
	CONSTRAINT uni_users_username UNIQUE (username),
	CONSTRAINT users_pkey PRIMARY KEY (id)
);
