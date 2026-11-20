CREATE TABLE role (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE user (
    id            INTEGER PRIMARY KEY,
    login         TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    role_id       INTEGER NOT NULL REFERENCES role (id)
);

CREATE TABLE category (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE product (
    id              INTEGER PRIMARY KEY,
    name            TEXT    NOT NULL,
    description     TEXT    NOT NULL,
    price           REAL    NOT NULL CHECK (price >= 0),
    image_file_name TEXT    NOT NULL,
    category_id     INTEGER NOT NULL REFERENCES category (id),
    stock           INTEGER NOT NULL CHECK (stock >= 0),
    pack_size       INTEGER CHECK (pack_size IS NULL OR pack_size > 0),
    is_available    INTEGER NOT NULL
);

CREATE TABLE review (
    id         INTEGER PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES product (id),
    user_id    INTEGER NOT NULL REFERENCES user (id),
    rating     INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text       TEXT    NOT NULL,
    created_at INTEGER NOT NULL,
    UNIQUE (product_id, user_id)
);

CREATE TABLE cart_item (
    user_id    INTEGER NOT NULL REFERENCES user (id),
    product_id INTEGER NOT NULL REFERENCES product (id),
    quantity   INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (user_id, product_id)
);

CREATE TABLE favorite (
    user_id    INTEGER NOT NULL REFERENCES user (id),
    product_id INTEGER NOT NULL REFERENCES product (id),
    PRIMARY KEY (user_id, product_id)
);

CREATE TABLE pickup_point (
    id      INTEGER PRIMARY KEY,
    name    TEXT NOT NULL,
    address TEXT NOT NULL
);

CREATE TABLE order_status (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE delivery_method (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE orders (
    id                 INTEGER PRIMARY KEY,
    user_id            INTEGER NOT NULL REFERENCES user (id),
    created_at         INTEGER NOT NULL,
    status_id          INTEGER NOT NULL REFERENCES order_status (id),
    delivery_method_id INTEGER NOT NULL REFERENCES delivery_method (id),
    delivery_address   TEXT,
    pickup_point_id    INTEGER REFERENCES pickup_point (id)
);

CREATE TABLE order_item (
    id         INTEGER PRIMARY KEY,
    order_id   INTEGER NOT NULL REFERENCES orders (id),
    product_id INTEGER NOT NULL REFERENCES product (id),
    quantity   INTEGER NOT NULL CHECK (quantity > 0),
    unit_price REAL    NOT NULL
);
