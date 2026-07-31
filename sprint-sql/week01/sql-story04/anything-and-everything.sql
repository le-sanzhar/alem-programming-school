
SELECT product_id, name, price
FROM products
WHERE price > (
    SELECT price
    FROM products
    WHERE rating = 4.8
    LIMIT 1
);

SELECT product_id, name, price
FROM products
WHERE price > (
    SELECT MAX(price)
    FROM products
    WHERE rating = 4.8
);
