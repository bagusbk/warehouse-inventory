CREATE TABLE trx_out_header (
    trxoutpk SERIAL PRIMARY KEY,
    trxoutno VARCHAR(50) NOT NULL,
    whsidf INT NOT NULL,
    trxoutdate DATE NOT NULL,
    trxoutsuppidf INT NOT NULL,
    trxoutnotes VARCHAR(255),

    FOREIGN KEY (whsidf) REFERENCES warehouses(whspk),
    FOREIGN KEY (trxoutsuppidf) REFERENCES suppliers(supplierpk)
);