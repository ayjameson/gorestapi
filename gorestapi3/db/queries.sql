-- name: GetMenu :one
select id, item, price from menus where id = $1;

-- name: ListMenus :many
select id, item, price from menus order by id;

-- name: CreateMenu :one
insert into menus (item, price)
values ($1, $2)
returning id, item, price;
