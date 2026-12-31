-- How good the tests are, measured by automatic/measure.sh.
CREATE TABLE measurements (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text NOT NULL,             -- "coverage", or the package of a mutation test
    percent     double precision NOT NULL,
    commit      text NOT NULL,             -- the version of the code
    measured_at timestamptz NOT NULL DEFAULT now()
);
