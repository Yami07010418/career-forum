import axios from './api';
import store from '../store';
import { errorText } from '../i18n';

// 记录当前用户点过赞的帖子（存在浏览器本地，按用户区分）
// 后端目前不返回“我是否赞过”，所以换浏览器或清缓存后状态会丢失
function storageKey() {
  return 'liked_' + (store.getters.userID || 'guest');
}

export function readLiked() {
  try {
    return JSON.parse(localStorage.getItem(storageKey())) || {};
  } catch (e) {
    return {};
  }
}

function writeLiked(map) {
  try {
    localStorage.setItem(storageKey(), JSON.stringify(map));
  } catch (e) {
    // 存储不可用时忽略，只是刷新后不记得点赞状态
  }
}

export function isLiked(postId) {
  return !!readLiked()[postId];
}

// 切换点赞：没赞过就点赞（direction 1），赞过就取消（direction 0）
// 先在界面上立即更新，请求失败再回滚
export function toggleLike(post, onChange) {
  const id = String(post.id);
  const liked = isLiked(id);
  const delta = liked ? -1 : 1;

  const apply = (nowLiked, d) => {
    post.vote_num = (post.vote_num || 0) + d;
    const map = readLiked();
    if (nowLiked) map[id] = true;
    else delete map[id];
    writeLiked(map);
    onChange && onChange(nowLiked);
  };

  apply(!liked, delta);

  return axios({
    method: 'post',
    url: '/vote',
    data: JSON.stringify({ post_id: id, direction: liked ? '0' : '1' })
  })
    .then(res => {
      if (!res || res.code !== 1000) {
        apply(liked, -delta);
        alert(errorText(res, 'errors.voteFailed'));
      }
    })
    .catch(err => {
      console.error(err);
      apply(liked, -delta);
    });
}
