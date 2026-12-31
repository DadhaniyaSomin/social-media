create table follows
(
    follower_id bigint not null references users(id),
    followee_id bigint not null references users(id),
    created_at timestamptz not null default now(),
    -- 1. you can not same people twise 2. index so follower sits each other
    primary key(follower_id, followee_id),
    constraint no_self_follow check (follower_id <> followee_id)
); 

--non cluster indexes : for who follows me
create index follows_followee_id_follower_id on follows(followee_id, follower_id)