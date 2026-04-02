-- +migrate Up

CREATE TABLE IF NOT EXISTS university_alias (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  alias_name VARCHAR(128) NOT NULL,
  university_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_university_alias (alias_name),
  KEY idx_university_alias_univ (university_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS major_alias (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  alias_name VARCHAR(128) NOT NULL,
  major_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_major_alias (alias_name),
  KEY idx_major_alias_major (major_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

