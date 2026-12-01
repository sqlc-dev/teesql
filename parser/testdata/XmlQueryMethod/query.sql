SELECT doc.query('/order/item') FROM orders;
SELECT id, doc.value('(/order/@id)[1]', 'INT') AS order_id, doc.query('/order/item') AS items
FROM orders_xml WHERE doc.exist('/order[@status=sql:variable("@status")]') = 1;
SELECT o.doc.query('/order') FROM orders_xml AS o;
