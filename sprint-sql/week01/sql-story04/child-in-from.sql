SELECT rating, total_quantity, ROUND(average_price, 2) AS average_price
FROM (
    SELECT rating, 
           SUM(quantity) AS total_quantity, 
           AVG(price) AS average_price
    FROM products
    GROUP BY rating
) AS derived_table
WHERE total_quantity > 500;
