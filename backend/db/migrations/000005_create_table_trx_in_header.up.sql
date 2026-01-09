CREATE TABLE trx_in_header (
    trxinpk SERIAL PRIMARY KEY,
    trxinno VARCHAR(50) NOT NULL,
    whsidf INT NOT NULL,
    trxindate DATE NOT NULL,
    trxinsuppidf INT NOT NULL,
    trxinnotes VARCHAR(255),

    FOREIGN KEY (whsidf) REFERENCES warehouses(whspk),
    FOREIGN KEY (trxinsuppidf) REFERENCES suppliers(supplierpk)
);
