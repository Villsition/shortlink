CREATE DATABASE short_link;

USE short_link;

CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)

CREATE TABLE short_links (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT DEFAULT NULL,
    short_code VARCHAR(10) NOT NULL UNIQUE,
    long_url VARCHAR(2048) NOT NULL,
    status TINYINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expire_at TIMESTAMP DEFAULT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_user_id (user_id),
    INDEX idx_short_code (short_code),
    INDEX idx_expire_at (expire_at),
    INDEX idx_status (status),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

ALTER TABLE short_links MODIFY id BIGINT NOT NULL;

DESC short_links;

CREATE TABLE products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    cover_image VARCHAR(255),

    price DECIMAL(10,2) NOT NULL,
    stock INT NOT NULL DEFAULT 0,
    sold INT NOT NULL DEFAULT 0,

    seckill_start_time TIMESTAMP NOT NULL,
    seckill_end_time TIMESTAMP NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    status TINYINT DEFAULT 1,

    INDEX idx_seckill_time (seckill_start_time, seckill_end_time),
    INDEX idx_status (status),
    INDEX idx_name (name)
);

ALTER TABLE short_links ADD COLUMN product_id INT DEFAULT NULL;
ALTER TABLE short_links ADD INDEX idx_product_id (product_id);
ALTER TABLE short_links ADD COLUMN view_counts INT DEFAULT 0;
ALTER TABLE short_links ADD COLUMN is_seckill TINYINT DEFAULT 0;
ALTER TABLE short_links ADD FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE;
ALTER TABLE products ADD COLUMN user_id INT DEFAULT NULL;
ALTER TABLE products ADD FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE products ADD INDEX idx_user_id (user_id);

SHOW CREATE TABLE short_links;

ALTER TABLE short_links DROP FOREIGN KEY short_links_ibfk_2;
ALTER TABLE short_links 
ADD CONSTRAINT fk_short_links_product 
FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE SET NULL;

CREATE TABLE orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_no VARCHAR(32) NOT NULL UNIQUE,
    user_id INT NOT NULL,
    product_id INT NOT NULL,
    product_name VARCHAR(255),
    product_image VARCHAR(255),
    price DECIMAL(10,2) NOT NULL,
    original_price DECIMAL(10,2),
    quantity INT DEFAULT 1,
    total_price DECIMAL(10,2),
    status TINYINT DEFAULT 1 COMMENT '状态:1待支付 2已支付 3已取消 4已完成 5退款中 6已退款',
    pay_time DATETIME DEFAULT NULL,
    remark VARCHAR(500),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_user_id (user_id),
    INDEX idx_product_id (product_id),
    INDEX idx_order_no (order_no),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;