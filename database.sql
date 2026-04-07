CREATE TYPE otp_status_enum AS ENUM ('created', 'validated', 'expired');

CREATE TABLE public.otps (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    identifier varchar(100) NOT NULL,
    otp_code varchar(6) NOT NULL,
    status otp_status_enum DEFAULT 'created' NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL,
    verified_at timestamptz NULL,
    count smallint DEFAULT 0 NOT NULL,
    CONSTRAINT otps_pkey PRIMARY KEY (id)
);

CREATE INDEX idx_otps_identifier_code ON public.otps (identifier, otp_code) 
WHERE status = 'created';