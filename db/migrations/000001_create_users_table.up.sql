CREATE TABLE
    `users` (
        `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
        `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        `updated_at` DATETIME NOT NULL,
        `username` VARCHAR(32) NOT NULL,
        `token_hash` VARCHAR(64) NOT NULL,
        `make` TEXT NOT NULL,
        `model` TEXT NOT NULL,
        `power_kw` SMALLINT UNSIGNED NOT NULL DEFAULT 0,
        `country` TEXT NOT NULL,
        `location_sharing` BOOLEAN NOT NULL DEFAULT FALSE,
        `latitude` DOUBLE NULL,
        `longitude` DOUBLE NULL,
        `location_updated_at` DATETIME (3) NULL,
        PRIMARY KEY (`id`),
        UNIQUE KEY `uq_users_username` (`username`),
        UNIQUE KEY `uq_users_token_hash` (`token_hash`)
    ) ENGINE = InnoDB CHARSET = utf8mb4;