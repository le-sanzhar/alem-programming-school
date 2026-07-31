SELECT rating, SUM(price * quantity) AS total_value
FROM products
GROUP BY rating
ORDER BY total_value DESC;
