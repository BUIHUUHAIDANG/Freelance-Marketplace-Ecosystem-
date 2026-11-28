CREATE USER IF NOT EXISTS 'dev'@'localhost';
CREATE USER IF NOT EXISTS 'khoa'@'localhost';
CREATE USER IF NOT EXISTS 'minh'@'localhost';

GRANT ALL PRIVILEGES ON freelancermarket.* TO 'dev'@'localhost';
GRANT ALL PRIVILEGES ON freelancermarket.* TO 'khoa'@'localhost';
GRANT ALL PRIVILEGES ON freelancermarket.* TO 'minh'@'localhost';