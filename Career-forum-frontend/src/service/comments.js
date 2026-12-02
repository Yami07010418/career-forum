import axios from './api';
import i18n, { errorText } from '../i18n';

/*
 * 评论（回答）接口，评论存在服务器上，所有人都能看到。
 * 对应后端 routes.go 里的：
 *   POST /post/:id/comment    发表评论（需要登录），请求体 { "content": "..." }
 *   GET  /comments/:id        获取评论，:id 是帖子 id
 */

const CODE_SUCCESS = 1000;
const CODE_SERVER_BUSY = 1005;

// 后端还没有“删除评论”接口。后端写好 DELETE /comments/:comment_id 之后，把它改成 true，删除按钮就会出现
export const DELETE_SUPPORTED = false;

function fail(res, fallbackKey) {
  const err = new Error(errorText(res, fallbackKey));
  err.code = res && res.code;
  return err;
}

// 把后端返回的评论整理成页面使用的格式。
// 后端目前只返回 comment_id、post_id、author_id、content；
// author_name 和 create_time 以后后端加上之后，这里会自动用上。
function normalize(c) {
  return {
    id: String(c.comment_id),
    post_id: String(c.post_id),
    author_id: String(c.author_id),
    author_name: c.author_name || '',
    content: c.content,
    create_time: c.create_time ? Date.parse(c.create_time) || null : null
  };
}

// 获取评论列表（最新的在前）。
// 兼容后端返回“一个数组”或“单个对象”两种格式
export function getComments(postId) {
  return axios({ method: 'get', url: `/comments/${postId}` }).then(res => {
    if (res && res.code === CODE_SUCCESS) {
      const data = res.data;
      const list = Array.isArray(data) ? data : data ? [data] : [];
      return list.map(normalize);
    }
    // 临时处理：后端在“这篇帖子还没有评论”时返回的是 1005（服务繁忙），当作没有评论。
    // 后端改成返回空数组之后，这一段可以删掉
    if (res && res.code === CODE_SERVER_BUSY) return [];
    throw fail(res, 'errors.unknown');
  });
}

// 发表评论。后端成功时不返回评论内容，页面发表后会重新获取列表
export function addComment(postId, content) {
  const text = (content || '').trim();
  if (!text) return Promise.reject(new Error(i18n.t('post.commentEmpty')));
  return axios({
    method: 'post',
    url: `/post/${postId}/comment`,
    data: JSON.stringify({ content: text })
  }).then(res => {
    if (!res || res.code !== CODE_SUCCESS) throw fail(res, 'errors.unknown');
  });
}

// 删除自己的评论（后端支持后使用，见上面的 DELETE_SUPPORTED）
export function deleteComment(commentId) {
  return axios({ method: 'delete', url: `/comments/${commentId}` }).then(res => {
    if (!res || res.code !== CODE_SUCCESS) throw fail(res, 'errors.unknown');
  });
}
