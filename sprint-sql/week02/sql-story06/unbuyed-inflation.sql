UPDATE tracks
SET UnitPrice = UnitPrice * 1.10
WHERE Milliseconds > 360000
AND track_id NOT IN (
    SELECT track_id
    FROM invoice_items
);