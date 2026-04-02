-- +migrate Up

CREATE TABLE IF NOT EXISTS source_seed (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  province_id BIGINT NULL,
  year INT NULL,
  seed_url VARCHAR(512) NOT NULL,
  notes VARCHAR(255) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_seed_url (seed_url),
  KEY idx_seed_province_year (province_id, year)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

