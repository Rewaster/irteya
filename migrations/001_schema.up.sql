-- Users: id, firstname, lastname, age, is_married, password (hashed). fullname = firstname + lastname in app.
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    firstname TEXT NOT NULL,
    lastname TEXT NOT NULL,
    age INT NOT NULL,
    is_married BOOLEAN NOT NULL DEFAULT false,
    password_hash TEXT NOT NULL
);

-- Products: id, description, tags, quantity, price (for order history).
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY,
    description TEXT NOT NULL,
    tags TEXT[] NOT NULL DEFAULT '{}',
    quantity INT NOT NULL DEFAULT 0,
    price BIGINT NOT NULL DEFAULT 0
);

-- Orders: one per order, user can have many.
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Order items: many per order, snapshot of product at order time (history).
CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL,
    quantity INT NOT NULL,
    unit_price BIGINT NOT NULL,
    product_description_snapshot TEXT NOT NULL,
    product_tags_snapshot TEXT[] NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
