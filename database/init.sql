
CREATE TABLE if not exists users(
    id     int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name   varchar(256) NOT NULL,
    email  varchar(256) NOT NULL UNIQUE,
    wallet int NOT NULL DEFAULT 0 CHECK (wallet >= 0)
);

CREATE TABLE if not exists batches_history (
    id     int GENERATED ALWAYS AS IDENTITY,
    coins_amount   int NOT NULL,
    user_id int NOT NULL REFERENCES users(id),
    updated_at timestamp not null,
    idempotency_key uuid
);

CREATE TABLE if not exists items (
    id               int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name             varchar(256) NOT NULL,
    cost             int NOT NULL CHECK (cost >= 0),
    coins_per_second int NOT NULL DEFAULT 1 CHECK (coins_per_second >= 0)
);

CREATE TABLE if not exists user_items (
    user_id  int NOT NULL REFERENCES users(id),
    item_id  int NOT NULL REFERENCES items(id),
    quantity int NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (user_id, item_id)
);

CREATE TABLE if not exists shop (
    item_id  int PRIMARY KEY REFERENCES items(id),
    stock    int NOT NULL CHECK (stock >= 0),
    discount int NOT NULL DEFAULT 0 CHECK (discount BETWEEN 0 AND 100)
);

COMMENT ON COLUMN items.coins_per_second IS 'How many coins the item passively gives the user every second';
COMMENT ON TABLE shop IS 'Resets every day to a random stock and random discount';
COMMENT ON COLUMN shop.discount IS 'Value is in percent';