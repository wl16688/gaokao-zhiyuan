-- +migrate Down

DROP TABLE IF EXISTS volunteer_plan_item;
DROP TABLE IF EXISTS volunteer_plan;
DROP TABLE IF EXISTS assessment_result;
DROP TABLE IF EXISTS assessment_template;
DROP TABLE IF EXISTS admission_record;
DROP TABLE IF EXISTS import_job;
DROP TABLE IF EXISTS source_file;
DROP TABLE IF EXISTS major_content;
DROP TABLE IF EXISTS university_content;
DROP TABLE IF EXISTS content_tag;
DROP TABLE IF EXISTS tag;
DROP TABLE IF EXISTS content_article;
DROP TABLE IF EXISTS university_major;
DROP TABLE IF EXISTS major;
DROP TABLE IF EXISTS university;
DROP TABLE IF EXISTS province;

