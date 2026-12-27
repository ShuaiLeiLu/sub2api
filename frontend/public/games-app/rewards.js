import { gameFetch, unwrapApi } from './auth.js';

export function createRewards({ $, post, escapeHTML, toast }) {
  const page = $('#reward-page');
  const confirm = $('#redeem-dialog');
  const message = $('#reward-message');
  const isVoucher = prize => prize?.category === '兑换券';
  let view, account, catalog, selected, request, orders = [], revision = 0;

  async function read(path, optionalAuth = true) {
    const { response, body } = await gameFetch(path, { timeoutMs: 10000, optionalAuth });
    if (!response.ok || (body && typeof body === 'object' && 'code' in body && body.code !== 0)) {
      throw new Error(body?.message || body?.error || '读取失败，请刷新重试。');
    }
    return unwrapApi(body);
  }

  function renderPrizes() {
    const { balance, prizes } = catalog;
    $('#reward-balance').hidden = balance === null;
    $('#reward-balance strong').textContent = balance ?? '';
    $('#prize-section').hidden = false;
    const newBtn = $('#prize-new');
    if (newBtn) newBtn.hidden = true;
    $('#prize-list').innerHTML = prizes.map(p => {
      const disabled = p.stock === 0 || balance === null || balance < p.cost;
      const label = p.stock === 0 ? '已兑完' : balance === null ? '登录后兑换' : balance < p.cost ? '积分不足' : '兑换';
      return `<li><div><small>${p.name === p.category ? '' : escapeHTML(p.category)}</small>
        <b>${escapeHTML(p.name)}</b><p>${escapeHTML(p.description)}</p>
        <small>${p.cost} 积分 / 件${p.stock === null ? '' : ` · 剩余 ${p.stock} ${isVoucher(p) ? '个码' : '件'}`}</small></div>
        <button type="button" class="btn btn-gold" data-prize="${p.id}" ${disabled ? 'disabled' : ''}>${label}</button></li>`;
    }).join('') || '<li>暂无上架奖品。</li>';
  }

  function renderOrders(more) {
    $('#order-section').hidden = false;
    $('#order-more').hidden = !more;
    $('#order-list').innerHTML = orders.map(o => {
      const date = new Date(o.created_at).toLocaleString('zh-CN', { dateStyle: 'short', timeStyle: 'short', timeZone: 'Asia/Shanghai' });
      const voucher = isVoucher(o);
      const status = o.fulfilled_at ? '已发放' : (voucher ? '等待补充兑换码' : '待发放');
      return `<li><div><b>${escapeHTML(o.name)}</b><span>${escapeHTML(o.category)} · ${o.cost} 积分 · ${status}</span>
        <small>#${o.id} · ${date}</small>
        ${o.code ? `<div class="reward-code"><code aria-label="兑换码">${escapeHTML(o.code)}</code>
          <div><button type="button" class="text-link" data-copy-code="${o.id}">复制兑换码</button>
          <button type="button" class="text-link" data-open-redeem="1">去智算使用</button></div></div>` : ''}</div></li>`;
    }).join('') || '<li>暂无兑换记录。</li>';
  }

  async function loadOrders(current, append) {
    const cursor = append ? '?before=' + orders.at(-1).id : '';
    const result = await read('/api/v1/games/rewards/orders' + cursor, false);
    if (current !== revision) return;
    orders = append ? orders.concat(result.orders) : result.orders;
    renderOrders(result.more);
  }

  async function refresh() {
    const current = ++revision;
    if (!view) return;
    message.textContent = '正在读取…';
    try {
      const data = await read('/api/v1/games/rewards');
      if (current !== revision) return;
      catalog = data;
      renderPrizes();
      message.textContent = !account ? '登录后可查看余额并兑换奖品。' : '';
      if (account) await loadOrders(current, false);
    } catch (error) {
      if (current === revision) message.textContent = error.message;
    }
  }

  function show(next, profile) {
    const changed = next !== view || profile?.id !== account?.id;
    view = next;
    account = profile;
    page.hidden = !view;
    if (!view) {
      if (confirm?.open) confirm.close();
      return;
    }
    if (!changed) return;
    const title = $('#reward-title');
    if (title) title.textContent = '积分兑换';
    const subtitle = $('#reward-subtitle');
    if (subtitle) subtitle.textContent = '五款对战游戏共用永久积分余额，兑换仅扣除可用余额，不影响今日排行。';
    const ordersTitle = $('#orders-title');
    if (ordersTitle) ordersTitle.textContent = '我的兑换记录';
    const loginBtn = $('#reward-login');
    if (loginBtn) loginBtn.hidden = Boolean(account);
    const reviewSection = $('#score-review-section');
    if (reviewSection) reviewSection.hidden = true;
    const pointsSection = $('#point-rules');
    if (pointsSection) pointsSection.hidden = true;
    const usersSection = $('#point-users');
    if (usersSection) usersSection.hidden = true;
    $('#reward-balance').hidden = true;
    $('#prize-section').hidden = true;
    $('#order-section').hidden = true;
    orders = [];
    refresh();
  }

  page.addEventListener('click', async event => {
    const button = event.target.closest('button');
    if (!button || button.disabled) return;
    if (button.id === 'reward-refresh') {
      refresh();
      return;
    }
    if (button.id === 'order-more') {
      button.disabled = true;
      try { await loadOrders(revision, true); } catch (error) { toast(error.message); }
      finally { button.disabled = false; }
      return;
    }
    if (button.dataset.openRedeem) {
      if (window.parent && window.parent !== window) {
        window.parent.postMessage({ type: 'games:navigate-host', path: '/redeem' }, location.origin);
      } else {
        location.href = '/redeem';
      }
      return;
    }
    if (button.dataset.copyCode) {
      const order = orders.find(item => item.id === Number(button.dataset.copyCode));
      if (!order?.code) return;
      try {
        await navigator.clipboard.writeText(order.code);
        toast('兑换码已复制，请前往智算兑换页粘贴使用。');
      } catch {
        toast('无法自动复制，请选中上方兑换码手动复制。');
      }
      return;
    }
    if (button.dataset.prize) {
      selected = catalog.prizes.find(item => item.id === Number(button.dataset.prize));
      if (!selected) return;
      request = Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join('');
      $('#redeem-copy').textContent = `确认消耗 ${selected.cost} 积分兑换「${selected.name}」吗？${isVoucher(selected) ? '兑换成功后可立即在下方复制兑换码。' : ''}`;
      $('#redeem-error').hidden = true;
      confirm?.showModal();
    }
  });

  const redeemForm = $('#redeem-form');
  redeemForm?.addEventListener('submit', async event => {
    event.preventDefault();
    if (!selected) return;
    const button = event.submitter || redeemForm.querySelector('button[type="submit"]');
    if (button) button.disabled = true;
    $('#redeem-error').hidden = true;
    try {
      const receipt = await post('/api/v1/games/rewards/redeem', { prize: selected.id, cost: selected.cost, request }, false, { optionalAuth: false });
      confirm?.close();
      toast(`兑换成功，订单 #${receipt.id}`);
      refresh();
    } catch (error) {
      $('#redeem-error').textContent = error.message;
      $('#redeem-error').hidden = false;
    } finally {
      if (button) button.disabled = false;
    }
  });

  confirm?.addEventListener('click', event => {
    if (event.target.closest('[data-dismiss]')) confirm.close();
  });

  return { show };
}
