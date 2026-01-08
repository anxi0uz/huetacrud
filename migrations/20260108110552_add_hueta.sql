-- +goose Up
-- +goose StatementBegin
create table huetas(
    id serial primary key,
    name text not null,
    description text not null,
    quantity int not null
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists huetas
-- +goose StatementEnd
