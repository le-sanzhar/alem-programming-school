DELETE FROM tracks 
WHERE UnitPrice > 0.99
AND Trackid NOT IN (
    SELECT Trackid
    FROM invoice_items
);