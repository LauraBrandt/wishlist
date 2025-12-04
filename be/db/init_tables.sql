CREATE TABLE lists (
	id INT NOT NULL AUTO_INCREMENT,
    name VARCHAR(255),
    owner_id VARCHAR(255),
    owner_can_view BOOL,
    PRIMARY KEY (id)
);

CREATE TABLE items (
	id INT NOT NULL AUTO_INCREMENT,
	list_id INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_bought BOOL,
    PRIMARY KEY (id),
    FOREIGN KEY (list_id) REFERENCES lists(id)
);

CREATE TABLE notes (
	id INT NOT NULL AUTO_INCREMENT,
	list_id INT NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    user_name VARCHAR(255),
    text TEXT,
    PRIMARY KEY (id),
    FOREIGN KEY (list_id) REFERENCES lists(id)
);

CREATE INDEX index_name
ON items (list_id);

CREATE INDEX index_name
ON notes (list_id);
