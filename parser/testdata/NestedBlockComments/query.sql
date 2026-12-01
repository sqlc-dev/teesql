SELECT 1 /* outer /* inner */ still outer */ AS one;
SELECT id, /* the name */ name -- trailing
FROM authors /* outer /* nested /* deeper */ */ still a comment */
WHERE id > @min_id;
