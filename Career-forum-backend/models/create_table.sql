-- 用户表结构设计:建立表的sql语句
/*

AUTO_INCREMENT 代表自增id
还有一个user_id
为什么不使用数据库自增id作为user_id
1.别人在你的网站注册一个用户，拿到用户id就知道你这个网站里面有多少个用户
企业中一般使用分布式的id生成器，生产用户id,或者其他跟id有关的信息
分布式ID⽣生成器
分布式ID的特点
全局唯⼀一性：不不能出现有重复的ID标识，这是基本要求。
递增性：确保⽣生成ID对于⽤用户或业务是递增的。
高可⽤用性：确保任何时候都能⽣生成正确的ID。
高性能性：在⾼高并发的环境下依然表现良好。
不仅仅是⽤用于⽤用户ID，实际互联⽹网中有很多场景需要能够⽣生成类似MySQL⾃自增ID这样不不断增⼤大，同时⼜又
不会重复的id。以⽀支持业务中的高并发场景。
比较典型的场景有：电商促销时短时间内会有⼤大量量的订单涌⼊入到系统，⽐比如每秒10w+；明星出轨时微
博短时间内会产⽣生⼤大量量的相关微博转发和评论消息。在这些业务场景下将数据插⼊入数据库之前，我们需
要给这些订单和消息先分配⼀一个唯⼀一ID，然后再保存到数据库中。对这个id的要求是希望其中能带有⼀一
些时间信息，这样即使我们后端的系统对消息进⾏行行了了分库分表，也能够以时间顺序对这些消息进⾏行行排
序。
如果构建数据库数据表:
1.可以用命令行wins+R的方式进行构建数据表
2.goland本身可以嵌入数据库的工具，也可构建数据表
*/

CREATE TABLE `user` (

                        `id` bigint(20) NOT NULL AUTO_INCREMENT,
                        `user_id` bigint(20) NOT NULL,
                        `username` varchar(64) COLLATE utf8mb4_general_ci NOT NULL,
                        `password` varchar(64) COLLATE utf8mb4_general_ci NOT NULL,
                        `email` varchar(64) COLLATE utf8mb4_general_ci,
                        `gender` tinyint(4) NOT NULL DEFAULT '0',
                        `create_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
                        `update_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        PRIMARY KEY (`id`),
                        UNIQUE KEY `idx_username` (`username`) USING BTREE,
                        UNIQUE KEY `idx_user_id` (`user_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;