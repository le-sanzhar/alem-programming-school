SELECT i.InvoiceId, i.InvoiceDate, ii.TrackId, ii.UnitPrice, ii.Quantity
FROM 
invoices i
JOIN invoice_items ii USING (InvoiceId)
ORDER BY ii.UnitPrice DESC;
