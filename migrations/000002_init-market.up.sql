CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE DEFAULT 'user' CHECK (name IN ('user', 'admin'))
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
	login VARCHAR(100) NOT NULL UNIQUE CHECK (login ~ '^[a-zA-Z0-9_]{3,50}$'),
	full_name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE CHECK (email ~ '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
	image VARCHAR(255) CHECK (image ~ '^/images/users/[a-z0-9_]+\.(jpg|jpeg|png|gif)$'), -- путь к изображению	
    password_hash VARCHAR(255) NOT NULL, -- хеш для безопасноти данных
    role_id INTEGER REFERENCES roles(id) ON DELETE SET NULL, 
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
	type VARCHAR(50) NOT NULL CHECK (type IN ('сыпучий', 'желеобразный')),
	image VARCHAR(255) CHECK (image ~ '^/images/products/[a-z0-9_]+\.(jpg|jpeg|png|gif)$'), -- путь к изображению 
    price DECIMAL(10,2) NOT NULL CHECK (price > 0 AND price < 1000000),
    category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
    stock INTEGER DEFAULT 0 CHECK (stock >= 0)
);

CREATE TABLE cart (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cart_items (
    id SERIAL PRIMARY KEY,
    cart_id INTEGER REFERENCES cart(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0)
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    delivery_address TEXT NOT NULL CHECK (delivery_address ~ '^([А-ЯЁ][а-яё]+)(\s[А-ЯЁ][а-яё]+)*,\s([А-ЯЁа-яё\s\-]+),\s([А-ЯЁа-яё\s\-]+),\s([А-ЯЁа-яё\s\-,.0-9]+),\s(д|дом)\.?\s?(\d+)([А-Яа-я]?)(\s?[\\/]\s?\d+)?(,\s?(кв|квартира)\.?\s?(\d+)([А-Яа-я]?))?$'), 
	-- Россия, Московская область, Москва, ул. Тверская, д. 10
    order_status VARCHAR(50) DEFAULT 'pending' CHECK (order_status IN ('pending', 'processing', 'shipped', 'delivered', 'cancelled')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
	price_at_order DECIMAL(10,2) NOT NULL
);

CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
    payment_method VARCHAR(50) NOT NULL CHECK (payment_method IN ('Cash', 'Card')),
    amount DECIMAL(10,2) NOT NULL CHECK (amount >= 0),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);







-- индексы для увеличения скорости поиска
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_products_name ON products(name);
CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_orders_user ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(order_status);
CREATE INDEX idx_cart_user ON cart(user_id);


CREATE INDEX idx_orders_user_status ON orders(user_id, order_status);
CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_product ON order_items(product_id);
CREATE INDEX idx_cart_items_cart ON cart_items(cart_id);
CREATE INDEX idx_transactions_order ON transactions(order_id);