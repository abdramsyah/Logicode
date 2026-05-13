CREATE TYPE otp_statuses AS ENUM ('created', 'validated', 'expired');

CREATE TABLE otps (
    id BIGSERIAL NOT NULL,
    user_id VARCHAR(100) NOT NULL,
    otp_code VARCHAR(6) NOT NULL,
    status otp_statuses NOT NULL DEFAULT 'created'::otp_statuses,
    expired_at TIMESTAMP NOT NULL,
    validated_at TIMESTAMP NULL,
    created_at TIMESTAMP NULL DEFAULT NOW(),
    updated_at TIMESTAMP NULL DEFAULT NOW(),
    CONSTRAINT otps_pkey PRIMARY KEY (id)
);

CREATE INDEX idx_otps_user_id_created_at ON otps (user_id, created_at DESC);
CREATE INDEX idx_otps_user_status_expired_at ON otps (user_id, status, expired_at DESC);
