export default {
  games: {
    title: 'Games Hub',
    description: 'Real-time Gomoku, Go, Xiangqi, Junqi, Dou Dizhu and point rewards',
    names: {
      gomoku: 'Gomoku',
      go: 'Go',
      xiangqi: 'Xiangqi',
      junqi: 'Junqi',
      ddz: 'Dou Dizhu'
    },
    admin: {
      title: 'Games Admin',
      description: 'Configure game win points, player wallets, prizes, voucher pools and anti-cheat reviews',
      engineOnline: 'Engine Online',
      engineOffline: 'Engine Offline',
      openHall: 'Open Games Hub',
      loadMore: 'Load More',
      tabs: {
        rules: 'Point Rules',
        users: 'Player Points',
        prizes: 'Prizes & Orders',
        reviews: 'Score Reviews'
      },
      rules: {
        heading: 'Win Point Rules',
        hint: 'Setting 0 still records wins/losses with 0 points awarded. Rules apply to future settlements only.',
        boardUnit: 'Points per win',
        ddzUnit: 'Base points × deal score'
      },
      users: {
        heading: 'Player Point Wallets',
        hint: 'Manual adjustments only affect spendable balance and are logged with admin ID and reason.',
        searchPlaceholder: 'Search user ID or nickname',
        colId: 'User ID',
        colName: 'Nickname',
        colBalance: 'Balance',
        adjust: 'Adjust',
        empty: 'No player point records yet.',
        adjustTitle: 'Adjust Points · {name} (#{id})',
        currentBalance: 'Current balance: {balance}',
        deltaLabel: 'Delta (+/-)',
        reasonLabel: 'Reason',
        reasonPlaceholder: 'e.g. Event bonus / correction',
        submitAdjust: 'Confirm',
        recentAdjustments: 'Recent Adjustments',
        afterBalance: 'After: {balance}',
        noAdjustments: 'No manual adjustments yet.'
      },
      prizes: {
        heading: 'Prizes & Voucher Code Pool',
        hint: 'Voucher prizes compute stock from unused codes; newly imported codes auto-fulfill waiting orders first.',
        addPrize: 'Add Prize',
        createTitle: 'Create Prize',
        editTitle: 'Edit Prize',
        category: 'Category',
        name: 'Prize Name',
        namePlaceholder: 'Leave blank to use category name',
        cost: 'Point Cost',
        stock: 'Stock',
        unlimited: 'Unlimited',
        remaining: 'Remaining',
        pointsUnit: 'pts',
        description: 'Description',
        codesLabel: 'Import Voucher Codes (one per line, up to 200)',
        codesPlaceholder: 'Paste unused redeem codes, one per line',
        activeLabel: 'Active',
        active: 'Active',
        inactive: 'Inactive',
        empty: 'No prizes configured yet.'
      },
      orders: {
        heading: 'Redemption Orders',
        colUser: 'User',
        colPrize: 'Prize',
        colCost: 'Cost',
        colStatus: 'Status',
        colTime: 'Created At',
        fulfilled: 'Fulfilled',
        waitingCodes: 'Waiting for Codes',
        pending: 'Pending',
        markFulfilled: 'Mark Fulfilled',
        empty: 'No redemption orders yet.'
      },
      reviews: {
        heading: 'Anti-Cheat Score Reviews',
        hint: 'Matches flagged by fair-play rules are held from leaderboards and wallets until reviewed.',
        pending: 'Pending',
        approved: 'Approved',
        rejected: 'Rejected',
        roomMeta: 'Room {room} · {seconds}s',
        won: 'Won',
        approve: 'Approve Points',
        reject: 'Cancel Scoring',
        empty: 'No flagged matches to review.',
        reasons: {
          duplicate_account: 'Same account occupied multiple seats',
          early_finish: 'Resigned, left or timed out under 90s',
          few_go_moves: 'Go match scored with fewer than 8 placements',
          repeat_opponent: 'Repeated wins against same opponent within 24h',
          many_wins: 'Too many wins within 30 minutes'
        }
      },
      messages: {
        saved: 'Saved successfully',
        savedWithCodes: 'Saved and imported {count} voucher codes',
        adjusted: 'Points adjusted successfully',
        fulfilled: 'Order marked as fulfilled',
        reviewApproved: 'Points approved and credited',
        reviewRejected: 'Match scoring cancelled'
      }
    }
  }
}
