create table menus (
  id serial primary key,
  item text not null,
  price numeric(10,2) not null
);
