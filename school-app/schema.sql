-- Safe, non-destructive setup for the Go school-app tutorial.
-- This script creates missing tables; it does NOT truncate or delete existing student data.
CREATE DATABASE IF NOT EXISTS db_school CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE db_school;

CREATE TABLE IF NOT EXISTS majors (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100) NOT NULL UNIQUE
) ENGINE=InnoDB;

INSERT IGNORE INTO majors(name) VALUES
('Informatics'), ('Information Systems'), ('Computer Science');

CREATE TABLE IF NOT EXISTS students (
  id INT AUTO_INCREMENT PRIMARY KEY,
  nim VARCHAR(30) NOT NULL UNIQUE,
  name VARCHAR(150) NOT NULL,
  major_id INT NOT NULL,
  CONSTRAINT fk_students_major FOREIGN KEY (major_id) REFERENCES majors(id) ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS users (
  id INT AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(80) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,
  role ENUM('admin','staff') NOT NULL DEFAULT 'staff'
) ENGINE=InnoDB;

-- Add sample records only when the table is empty.
INSERT INTO students(nim,name,major_id)
SELECT '2301001','Andi Pratama',1
WHERE NOT EXISTS (SELECT 1 FROM students);
INSERT IGNORE INTO students(nim,name,major_id) VALUES
('2301002','Siti Rahma',2), ('2301003','Budi Santoso',1), ('2301004','Dewi Lestari',3);
