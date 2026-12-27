export default {
  games: {
    title: '娱乐中心',
    description: '五子棋、围棋、象棋、军棋与斗地主实时对战及积分兑换',
    names: {
      gomoku: '五子棋',
      go: '围棋',
      xiangqi: '中国象棋',
      junqi: '军棋',
      ddz: '斗地主'
    },
    admin: {
      title: '娱乐管理',
      description: '管理游戏胜局积分规则、玩家积分钱包、奖品与手工兑换码池及反作弊积分复核',
      engineOnline: '对局引擎在线',
      engineOffline: '对局引擎离线',
      openHall: '前往娱乐中心',
      loadMore: '加载更多',
      tabs: {
        rules: '胜局积分',
        users: '玩家积分',
        prizes: '奖品与订单',
        reviews: '积分复核'
      },
      rules: {
        heading: '胜局积分设置',
        hint: '设为 0 时仍记录胜负但奖励 0 分；结算按对局结束时的配置执行，历史积分保持原值。',
        boardUnit: '每胜一局奖励积分',
        ddzUnit: '牌局分 × 底分奖励'
      },
      users: {
        heading: '玩家积分管理',
        hint: '人工调整仅影响可用余额，所有增减操作均保留原因与管理员记录。',
        searchPlaceholder: '搜索用户 ID 或昵称',
        colId: '用户 ID',
        colName: '昵称',
        colBalance: '可用积分',
        adjust: '调整积分',
        empty: '暂无玩家积分记录。',
        adjustTitle: '调整积分 · {name} (#{id})',
        currentBalance: '当前可用积分：{balance}',
        deltaLabel: '积分变动（正加负减）',
        reasonLabel: '调整原因',
        reasonPlaceholder: '例如：活动奖励 / 异常补扣',
        submitAdjust: '确认调整',
        recentAdjustments: '最近调整记录',
        afterBalance: '调整后 {balance}',
        noAdjustments: '暂无人工调整记录。'
      },
      prizes: {
        heading: '奖品与兑换码池',
        hint: '「兑换券」类型按剩余可用兑换码自动计算库存；新录入的码会优先自动补发给已有待发订单。',
        addPrize: '新增奖品',
        createTitle: '新增奖品',
        editTitle: '编辑奖品',
        category: '奖品类型',
        name: '奖品名称',
        namePlaceholder: '留空默认使用类型名',
        cost: '所需积分',
        stock: '库存数量',
        unlimited: '不限库存',
        remaining: '剩余',
        pointsUnit: '积分',
        description: '奖品说明',
        codesLabel: '录入兑换码（每行一个，每次最多 200 个）',
        codesPlaceholder: '每行粘贴一个未使用的智算兑换码',
        activeLabel: '上架展示',
        active: '已上架',
        inactive: '已下架',
        empty: '还没有配置奖品。'
      },
      orders: {
        heading: '兑换订单',
        colUser: '用户',
        colPrize: '奖品',
        colCost: '消耗积分',
        colStatus: '状态',
        colTime: '兑换时间',
        fulfilled: '已发放',
        waitingCodes: '等待补充兑换码',
        pending: '待发放',
        markFulfilled: '标记已发放',
        empty: '暂无兑换订单。'
      },
      reviews: {
        heading: '反作弊积分复核',
        hint: '触发风控规则的对局会暂缓入榜与入账，管理员核查后可决定补发积分或取消计分。',
        pending: '待复核',
        approved: '已补发',
        rejected: '已取消计分',
        roomMeta: '房间 {room} · 用时 {seconds} 秒',
        won: '胜',
        approve: '补发积分',
        reject: '取消计分',
        empty: '暂无需要复核的异常对局。',
        reasons: {
          duplicate_account: '同一账号占用多个座位',
          early_finish: '开局未满 90 秒即认输/离场/超时',
          few_go_moves: '围棋落子少于 8 手即数子',
          repeat_opponent: '24 小时内反复击败同一对手',
          many_wins: '30 分钟内集中获胜场次过多'
        }
      },
      messages: {
        saved: '保存成功',
        savedWithCodes: '保存成功，已入库 {count} 个新兑换码',
        adjusted: '积分调整成功',
        fulfilled: '订单已标记发放',
        reviewApproved: '已批准并补发积分',
        reviewRejected: '已取消本局计分'
      }
    }
  }
}
