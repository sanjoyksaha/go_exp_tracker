
-- +goose Up

CREATE TABLE users (
                       id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
                       email         VARCHAR(255)    NOT NULL,
                       name          VARCHAR(100)    NOT NULL,
                       password_hash VARCHAR(255)    NOT NULL,
                       created_at    TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
                       updated_at    TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                       PRIMARY KEY (id),
                       UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
--;
CREATE TABLE categories (
                            id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
                            user_id    BIGINT UNSIGNED NOT NULL,
                            name       VARCHAR(100)    NOT NULL,
                            created_at TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
                            updated_at TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                            PRIMARY KEY (id),
                            UNIQUE KEY uq_categories_user_name (user_id, name),
                            CONSTRAINT fk_categories_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
--;
CREATE TABLE expenses (
                          id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
                          user_id      BIGINT UNSIGNED NOT NULL,
                          category_id  BIGINT UNSIGNED NULL,
                          amount       DECIMAL(12,2)   NOT NULL,
                          description  VARCHAR(255)    NOT NULL,
                          notes        TEXT            NULL,
                          expense_date DATE            NOT NULL,
                          created_at   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
                          updated_at   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                          PRIMARY KEY (id),
                          KEY idx_expenses_user_date (user_id, expense_date),
                          KEY idx_expenses_category (category_id),
                          CONSTRAINT fk_expenses_user     FOREIGN KEY (user_id)     REFERENCES users (id)      ON DELETE CASCADE,
                          CONSTRAINT fk_expenses_category FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE SET NULL,
                          CONSTRAINT chk_expenses_amount  CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci


-- +goose Down

DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS expenses;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS users;
