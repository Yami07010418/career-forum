/*
 * 社区显示配置（纯前端版本）
 * 社区数据来自后端 /community 接口。在后端改名之前，前端按 community_id 把名字换成新名单，
 * 并控制排序、图标和隐藏。等后端数据库改好后，这里的 name 和后端一致，留着也不影响。
 *
 * 数据库现状（2026-11-22）：
 *   1 ES          → ES · 简历
 *   2 情报收集     → 公司情报
 *   3 面试经验     → 面试
 *   4 日语学习     → 日语学习
 *   5 计算机学习   → 技术准备
 *   在日生活       → 后端新增（计划 community_id = 6），按名字自动匹配
 */

const BY_ID = {
  1: { name: 'ES · 简历', icon: 'file-text', order: 1 },
  3: { name: '面试', icon: 'users', order: 2 },
  5: { name: '技术准备', icon: 'code', order: 3 },
  2: { name: '公司情报', icon: 'building', order: 4 },
  4: { name: '日语学习', icon: 'language', order: 5 }
};

// 后端新增的社区 ID 未知，先按名字匹配
const BY_NAME = {
  在日生活: { name: '在日生活', icon: 'home', order: 6 }
};

// 只有名字没有 ID 时（比如旧的收藏记录），按后端原名找回 ID
const OLD_NAME_TO_ID = { ES: 1, 情报收集: 2, 面试经验: 3, 日语学习: 4, 计算机学习: 5 };

// 暂时不让选的社区（需要隐藏某个社区时把它的 ID 填进来）
const HIDDEN_IDS = [];

function metaOf(community) {
  if (!community) return null;
  const id = community.community_id || OLD_NAME_TO_ID[community.community_name];
  return BY_ID[id] || BY_NAME[community.community_name] || null;
}

// 显示名：有配置用配置，没有就用后端原名
export function communityLabel(community) {
  const meta = metaOf(community);
  return (meta && meta.name) || (community && community.community_name) || '';
}

export function communityIcon(community) {
  const meta = metaOf(community);
  return (meta && meta.icon) || 'hash';
}

// 处理后端返回的社区列表：去掉隐藏的、换成新名字、按新顺序排列
export function normalizeCommunities(list) {
  return (list || [])
    .filter(c => !HIDDEN_IDS.includes(c.community_id))
    .map(c => ({
      ...c,
      community_name: communityLabel(c),
      icon: communityIcon(c),
      _order: (metaOf(c) && metaOf(c).order) || 99
    }))
    .sort((a, b) => a._order - b._order || a.community_id - b.community_id);
}
