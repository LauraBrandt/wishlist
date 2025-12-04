CREATE TABLE lists (
	id INT NOT NULL AUTO_INCREMENT,
    group_id INT,
    name VARCHAR(255),
    owner_user_id VARCHAR(128),
    owner_can_view BOOL,
    PRIMARY KEY (id)
);

CREATE TABLE items (
	id INT NOT NULL AUTO_INCREMENT,
    group_id INT,
	list_id INT NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    is_bought BOOL,
    PRIMARY KEY (id),
    FOREIGN KEY (list_id) REFERENCES lists(id)
);

CREATE TABLE notes (
	id INT NOT NULL AUTO_INCREMENT,
    group_id INT,
	list_id INT NOT NULL,
    user_id VARCHAR(128) NOT NULL,
    user_name VARCHAR(255),
    text TEXT,
    PRIMARY KEY (id),
    FOREIGN KEY (list_id) REFERENCES lists(id)
);

CREATE TABLE access (
    id INT NOT NULL AUTO_INCREMENT,
    group_id INT,
    user_id VARCHAR(128) NOT NULL,
    PRIMARY KEY (id)
);

CREATE INDEX lists_index
ON lists (group_id);

CREATE INDEX items_index
ON items (group_id, list_id);

CREATE INDEX notes_index
ON notes (group_id, list_id);

CREATE UNIQUE INDEX access_index
ON access (group_id, user_id);
