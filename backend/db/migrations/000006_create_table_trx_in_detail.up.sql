CREATE TABLE trx_in_detail (
    trxindpk SERIAL PRIMARY KEY,
    trxindf INT NOT NULL,
    trxindproductidf INT NOT NULL,
    trxindqtydus INT NOT NULL DEFAULT 0,
    trxindqtypcs INT NOT NULL DEFAULT 0,

    FOREIGN KEY (trxindf) REFERENCES trx_in_header(trxinpk)
        ON DELETE CASCADE,
    FOREIGN KEY (trxindproductidf) REFERENCES products(productpk)
);