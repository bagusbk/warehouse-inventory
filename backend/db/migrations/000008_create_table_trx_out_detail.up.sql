CREATE TABLE trx_out_detail (
    trxoutdpk SERIAL PRIMARY KEY,
    trxoutidf INT NOT NULL,
    trxoutdproductidf INT NOT NULL,
    trxoutdqtydus INT NOT NULL DEFAULT 0,
    trxoutdqtypcs INT NOT NULL DEFAULT 0,

    FOREIGN KEY (trxoutidf) REFERENCES trx_out_header(trxoutpk)
        ON DELETE CASCADE,
    FOREIGN KEY (trxoutdproductidf) REFERENCES products(productpk)
);