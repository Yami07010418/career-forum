/*
 * 社区显示配置
 * 社区数据来自后端 /community 接口（community_id 1~6）。
 * 前端按 community_id 决定图标和顺序；显示名和简介放在语言包里，支持日语、中文、英语。
 */

import i18n from '../i18n';

// 社区的图标和顺序；显示名和简介在语言包 i18n/*.js 的 community 里，按 ID 取
const BY_ID = {
  1: { icon: 'file-text', order: 1 },
  3: { icon: 'users', order: 2 },
  5: { icon: 'code', order: 3 },
  2: { icon: 'building', order: 4 },
  4: { icon: 'language', order: 5 },
  6: { icon: 'home', order: 6 }
};

// 只有名字没有 ID 时（比如旧的收藏记录），按后端原名找回 ID
const NAME_TO_ID = {
  ES: 1, 'ES · 简历': 1,
  情报收集: 2, 公司情报: 2,
  面试经验: 3, 面试: 3,
  日语学习: 4,
  计算机学习: 5, 技术准备: 5,
  在日生活: 6
};

// 暂时不让选的社区（需要隐藏某个社区时把它的 ID 填进来）
const HIDDEN_IDS = [];

export function communityId(community) {
  if (!community) return null;
  return community.community_id || NAME_TO_ID[community.community_name] || null;
}

// 显示名：语言包里有就用当前语言，没有就用后端原名
export function communityLabel(community) {
  const id = communityId(community);
  if (id && i18n.te(`community.names.${id}`)) return i18n.t(`community.names.${id}`);
  return (community && community.community_name) || '';
}

// 简介：语言包里有就用当前语言，没有就用后端原文
export function communityIntro(community) {
  const id = communityId(community);
  if (id && i18n.te(`community.intros.${id}`)) return i18n.t(`community.intros.${id}`);
  return (community && community.introduction) || '';
}

export function communityIcon(community) {
  const meta = BY_ID[communityId(community)];
  return (meta && meta.icon) || 'hash';
}

// “面试”社区里的分享帖按面经处理
export function isInterviewCommunity(community) {
  return communityId(community) === 3;
}

// 处理后端返回的社区列表：去掉隐藏的、加上图标、按顺序排列。
// 显示名不在这里固定下来，页面用 communityLabel() 取，这样切换语言时会跟着变
export function normalizeCommunities(list) {
  return (list || [])
    .filter(c => !HIDDEN_IDS.includes(c.community_id))
    .map(c => {
      const meta = BY_ID[communityId(c)];
      return { ...c, icon: communityIcon(c), _order: (meta && meta.order) || 99 };
    })
    .sort((a, b) => a._order - b._order || a.community_id - b.community_id);
}
