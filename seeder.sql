\set VERBOSITY terse

INSERT INTO accounts (name, currency, normal_balance)
VALUES ('bank', 'USD', 'debit') RETURNING id as bank \gset
INSERT INTO accounts (name, currency, normal_balance)
VALUES ('alice', 'USD', 'credit') RETURNING id as alice \gset
INSERT INTO accounts (name, currency, normal_balance)
VALUES ('bob', 'USD', 'credit') RETURNING id as bob \gset

BEGIN;
INSERT INTO transactions (description)
VALUES('alice deposits $50') RETURNING id AS tx \gset
 INSERT INTO entries (transaction_id, account_id, direction, amount, currency) VALUES
  (:'tx', :'bank', 'debit', 5000, 'USD'),
  (:'tx', :'alice', 'credit', 5000, 'USD');
COMMIT;

BEGIN;
INSERT INTO transactions (description)
VALUES('alice pays bob $20') RETURNING id AS tx \gset
 INSERT INTO entries (transaction_id, account_id, direction, amount, currency) VALUES
  (:'tx', :'alice', 'debit', 2000, 'USD'),
  (:'tx', :'bob', 'credit', 2000, 'USD');
COMMIT;

SELECT name, balance
FROM account_balances
WHERE account_id IN (:'bank', :'alice', :'bob') 
ORDER BY NAME;

