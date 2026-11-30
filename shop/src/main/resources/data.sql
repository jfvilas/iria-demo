INSERT INTO product (id, name, price, stock) VALUES
    (1, 'Espresso machine', 249.00, 1000000),
    (2, 'Grinder', 129.00, 1000000),
    (3, 'Coffee beans, 1 kg', 24.50, 1000000),
    (4, 'Limited edition kettle', 89.00, 0)
ON CONFLICT (id) DO NOTHING;
