CREATE TABLE IF NOT EXISTS connections (
    id INT AUTO_INCREMENT PRIMARY KEY,
    client_address VARCHAR(255),
    server_uuid VARCHAR(255)
);