-- Every company on the sponsor register, and what the search command learned
-- about it. The KvK number is not unique: a few are empty or shared.
CREATE TABLE companies (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text NOT NULL,
    kvk         text NOT NULL,
    on_register boolean NOT NULL DEFAULT true, -- false when it left the register
    board       text NOT NULL DEFAULT '',      -- the kind of job site, empty when there is nothing to read
    slug        text NOT NULL DEFAULT '',
    website     text NOT NULL DEFAULT '',
    proof       text NOT NULL DEFAULT '' CHECK (proof IN ('', 'name', 'kvk')),
    checked_on  date, -- empty when not searched yet
    UNIQUE (name, kvk)
);
