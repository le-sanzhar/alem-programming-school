SELECT rating, AVG(price) as  avg_price, SUM(quantity) as total_quantity
FROM products
GROUP BY rating
ORDER BY rating DESC;
