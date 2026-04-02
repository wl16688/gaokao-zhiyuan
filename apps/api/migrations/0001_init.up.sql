-- +migrate Up
-- MVP 核心表结构（与 docs/开发对齐文档保持一致，后续可迭代）

CREATE TABLE IF NOT EXISTS province (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  code VARCHAR(32) NOT NULL UNIQUE,
  name VARCHAR(64) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS university (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(128) NOT NULL,
  short_name VARCHAR(64) NULL,
  province_id BIGINT NULL,
  city VARCHAR(64) NULL,
  level_tags VARCHAR(255) NULL,
  website VARCHAR(255) NULL,
  intro MEDIUMTEXT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_university_name (name),
  KEY idx_university_province (province_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS major (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  code VARCHAR(32) NULL,
  name VARCHAR(128) NOT NULL,
  category_lv1 VARCHAR(64) NULL,
  category_lv2 VARCHAR(64) NULL,
  intro MEDIUMTEXT NULL,
  core_courses MEDIUMTEXT NULL,
  careers MEDIUMTEXT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_major_name (name),
  KEY idx_major_category (category_lv1, category_lv2)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS university_major (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  university_id BIGINT NOT NULL,
  major_id BIGINT NOT NULL,
  degree_type VARCHAR(32) NULL,
  notes VARCHAR(255) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_univ_major (university_id, major_id),
  KEY idx_um_major (major_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS content_article (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  type VARCHAR(32) NOT NULL,
  title VARCHAR(255) NOT NULL,
  summary VARCHAR(512) NULL,
  content_md MEDIUMTEXT NOT NULL,
  cover_image VARCHAR(255) NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'draft',
  author_id BIGINT NULL,
  published_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_article_type_status (type, status),
  FULLTEXT KEY ftx_article_title (title)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS tag (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  type VARCHAR(32) NOT NULL,
  name VARCHAR(64) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_tag (type, name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS content_tag (
  content_id BIGINT NOT NULL,
  tag_id BIGINT NOT NULL,
  PRIMARY KEY (content_id, tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS university_content (
  university_id BIGINT NOT NULL,
  content_id BIGINT NOT NULL,
  PRIMARY KEY (university_id, content_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS major_content (
  major_id BIGINT NOT NULL,
  content_id BIGINT NOT NULL,
  PRIMARY KEY (major_id, content_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS source_file (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  province_id BIGINT NULL,
  year INT NULL,
  source_url VARCHAR(512) NULL,
  file_type VARCHAR(16) NOT NULL,
  file_hash VARCHAR(64) NOT NULL,
  stored_path VARCHAR(255) NOT NULL,
  fetched_at DATETIME NULL,
  uploaded_by BIGINT NULL,
  parse_status VARCHAR(16) NOT NULL DEFAULT 'pending',
  parse_version VARCHAR(32) NOT NULL DEFAULT 'v1',
  notes VARCHAR(255) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_source_hash (file_hash),
  KEY idx_source_province_year (province_id, year)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS import_job (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  source_file_id BIGINT NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  total_rows INT NOT NULL DEFAULT 0,
  success_rows INT NOT NULL DEFAULT 0,
  fail_rows INT NOT NULL DEFAULT 0,
  error_log MEDIUMTEXT NULL,
  started_at DATETIME NULL,
  finished_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_import_status (status),
  KEY idx_import_source (source_file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS admission_record (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  province_id BIGINT NOT NULL,
  year INT NOT NULL,
  batch_code VARCHAR(32) NOT NULL,
  batch_name_raw VARCHAR(64) NULL,
  subject_type VARCHAR(32) NOT NULL,
  select_requirements VARCHAR(255) NULL,
  university_id BIGINT NOT NULL,
  major_id BIGINT NULL,
  group_code VARCHAR(64) NULL,

  min_score DECIMAL(6,2) NULL,
  min_rank INT NULL,
  avg_score DECIMAL(6,2) NULL,
  plan_count INT NULL,
  filed_score DECIMAL(6,2) NULL,

  data_quality_level CHAR(1) NOT NULL DEFAULT 'C',
  source_file_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

  KEY idx_adm_query (province_id, year, batch_code, subject_type),
  KEY idx_adm_univ_major_year (university_id, major_id, year),
  KEY idx_adm_source (source_file_id),
  UNIQUE KEY uk_adm_dedup (
    province_id, year, batch_code, subject_type,
    university_id, COALESCE(major_id, 0), COALESCE(group_code, '')
  )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS assessment_template (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL,
  version VARCHAR(32) NOT NULL,
  schema_json JSON NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_assess_tpl (name, version)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS assessment_result (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  template_id BIGINT NOT NULL,
  result_json JSON NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_assess_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS volunteer_plan (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  province_id BIGINT NOT NULL,
  score DECIMAL(6,2) NULL,
  rank INT NULL,
  subject_type VARCHAR(32) NOT NULL,
  preferences_json JSON NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_plan_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS volunteer_plan_item (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  plan_id BIGINT NOT NULL,
  university_id BIGINT NOT NULL,
  major_id BIGINT NULL,
  batch_code VARCHAR(32) NOT NULL,
  risk_level VARCHAR(8) NOT NULL,
  reason_json JSON NULL,
  sort_no INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_plan_items (plan_id, sort_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

