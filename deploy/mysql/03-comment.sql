-- 评论表。
-- 全新部署（数据库是空的）时，docker 会按文件名顺序自动执行 deploy/mysql 下的脚本。
-- 已经在运行的线上数据库不会自动执行，需要手动执行一次（见 DEPLOY.md）。
-- 用的是 IF NOT EXISTS，重复执行不会报错，也不会覆盖已有数据。
SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS `comment` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `comment_id` bigint(20) NOT NULL COMMENT '评论id（雪花算法，对外使用）',
  `post_id` bigint(20) NOT NULL COMMENT '所属帖子id',
  `author_id` bigint(20) NOT NULL COMMENT '作者的用户id',
  `content` varchar(2000) NOT NULL COMMENT '评论内容',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '1正常 0已删除（软删除）',
  `create_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_comment_id` (`comment_id`),
  KEY `idx_post_id` (`post_id`, `create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
