CREATE TABLE users
(
    id serial primary key,
    name varchar(255) not null,
    username varchar(255) not null unique,
    password_hash varchar(255) not null
);

CREATE TABLE recipes
(
    id serial primary key,
    user_id int not null references users(id) on delete cascade,
    title varchar(255) not null,
    description varchar(255),
    published boolean default false,
    stars int default 0,
    rating_count int default 0,
    tags varchar(255)[]
);

CREATE TABLE saved_recipes
(
    id serial primary key,
    user_id int not null references users(id) on delete cascade,
    recipe_id int not null references recipes(id) on delete cascade
);

CREATE TABLE evaluations
(
    id serial primary key,
    user_id integer not null references users(id) on delete cascade,
    recipe_id integer not null references recipes(id) on delete cascade,
    text varchar(255),
    stars int not null,
    UNIQUE(user_id, recipe_id)
);