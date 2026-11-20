CREATE TABLE Role (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE User (
    id           INTEGER PRIMARY KEY,
    login        TEXT    NOT NULL UNIQUE,
    passwordHash TEXT    NOT NULL,
    roleId       INTEGER NOT NULL REFERENCES Role (id)
);

CREATE TABLE Category (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE Product (
    id            INTEGER PRIMARY KEY,
    name          TEXT    NOT NULL,
    description   TEXT    NOT NULL,
    price         REAL    NOT NULL CHECK (price >= 0),
    imageFileName TEXT    NOT NULL,
    categoryId    INTEGER NOT NULL REFERENCES Category (id),
    stock         INTEGER NOT NULL CHECK (stock >= 0),
    packSize      INTEGER CHECK (packSize IS NULL OR packSize > 0),
    isAvailable   INTEGER NOT NULL
);

CREATE TABLE Review (
    id        INTEGER PRIMARY KEY,
    productId INTEGER NOT NULL REFERENCES Product (id),
    userId    INTEGER NOT NULL REFERENCES User (id),
    rating    INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text      TEXT    NOT NULL,
    createdAt INTEGER NOT NULL,
    UNIQUE (productId, userId)
);

CREATE TABLE CartItem (
    userId    INTEGER NOT NULL REFERENCES User (id),
    productId INTEGER NOT NULL REFERENCES Product (id),
    quantity  INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (userId, productId)
);

CREATE TABLE Favorite (
    userId    INTEGER NOT NULL REFERENCES User (id),
    productId INTEGER NOT NULL REFERENCES Product (id),
    PRIMARY KEY (userId, productId)
);

CREATE TABLE PickupPoint (
    id      INTEGER PRIMARY KEY,
    name    TEXT    NOT NULL,
    address TEXT    NOT NULL
);

CREATE TABLE OrderStatus (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE DeliveryMethod (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE "Order" (
    id               INTEGER PRIMARY KEY,
    userId           INTEGER NOT NULL REFERENCES User (id),
    createdAt        INTEGER NOT NULL,
    statusId         INTEGER NOT NULL REFERENCES OrderStatus (id),
    deliveryMethodId INTEGER NOT NULL REFERENCES DeliveryMethod (id),
    deliveryAddress  TEXT,
    pickupPointId    INTEGER REFERENCES PickupPoint (id)
);

CREATE TABLE OrderItem (
    id        INTEGER PRIMARY KEY,
    orderId   INTEGER NOT NULL REFERENCES "Order" (id),
    productId INTEGER NOT NULL REFERENCES Product (id),
    quantity  INTEGER NOT NULL CHECK (quantity > 0),
    unitPrice REAL    NOT NULL
);
