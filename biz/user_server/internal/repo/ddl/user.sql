-- auto-generated definition
create table user
(
    id          bigint auto_increment comment '用户ID'
        primary key,
    username    varchar(50)                        not null comment '用户名',
    password    varchar(100)                       not null comment '密码(加密存储)',
    phone       varchar(20)                        null comment '手机号',
    status      tinyint  default 1                 not null comment '状态 1-正常 0-禁用',
    create_time datetime default CURRENT_TIMESTAMP not null comment '创建时间',
    update_time datetime default CURRENT_TIMESTAMP not null on update CURRENT_TIMESTAMP comment '更新时间',
    constraint uk_phone
        unique (phone),
    constraint uk_username
        unique (username),
    primary key(id)
)
    comment '用户表' charset = utf8mb4;

