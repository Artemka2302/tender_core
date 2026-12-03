const els = {
  searchForm: document.querySelector('#searchForm'),
  query: document.querySelector('#query'),
  limit: document.querySelector('#limit'),
  dateFrom: document.querySelector('#dateFrom'),
  dateTo: document.querySelector('#dateTo'),
  purchaseId: document.querySelector('#purchaseId'),
  openById: document.querySelector('#openById'),
  searchButton: document.querySelector('#searchButton'),
  serviceState: document.querySelector('#serviceState'),
  progressPanel: document.querySelector('#progressPanel'),
  progressTitle: document.querySelector('#progressTitle'),
  progressText: document.querySelector('#progressText'),
  cancelButton: document.querySelector('#cancelButton'),
  errorPanel: document.querySelector('#errorPanel'),
  errorText: document.querySelector('#errorText'),
  resultSection: document.querySelector('#resultSection'),
  metrics: document.querySelector('#metrics'),
  results: document.querySelector('#results'),
  rawJson: document.querySelector('#rawJson'),
  downloadJson: document.querySelector('#downloadJson'),
  newSearch: document.querySelector('#newSearch'),
};

let activeController = null;
let progressTimer = null;
let lastPayload = null;

const unitNames = {
  sheet: 'лист', piece: 'шт.', set: 'компл.', unit: 'ед.', package: 'упак.', pack: 'пач.',
  roll: 'рулон', pair: 'пара', kilogram: 'кг', ton: 'т', square_meter: 'м²', cubic_meter: 'м³',
  linear_meter: 'пог. м', meter: 'м',
};

const categoryNames = {
  plywood: 'Фанера', wood_panel: 'Листовой материал', timber: 'Пиломатериал', fastener: 'Крепёж',
  paint: 'ЛКМ', other: 'Другая позиция',
};

const progressSteps = [
  ['Получаем карточки закупок', 'Сервис запрашивает тендеры и загружает полные карточки.'],
  ['Выбираем документы', 'Отбираются спецификации, расчёты цены и условия договора.'],
  ['Разбираем вложения', 'PDF, таблицы и документы превращаются в текст и структуру.'],
  ['Объединяем сведения', 'Позиции из API дополняются характеристиками и условиями из документов.'],
];

function pad(value) { return String(value).padStart(2, '0'); }

function localDateValue(date) {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function setDefaultDates() {
  const now = new Date();
  const from = new Date(now.getFullYear(), now.getMonth() - 1, 1);
  const to = new Date(now.getFullYear(), now.getMonth() + 2, 0);
  els.dateFrom.value = localDateValue(from);
  els.dateTo.value = localDateValue(to);
}

function withMoscowTime(date, endOfDay = false) {
  if (!date) return undefined;
  return `${date}T${endOfDay ? '23:59:59' : '00:00:00'}+03:00`;
}

function escapeHtml(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

function formatNumber(value, maximumFractionDigits = 2) {
  if (value === null || value === undefined || Number.isNaN(Number(value))) return 'Нет данных';
  return new Intl.NumberFormat('ru-RU', { maximumFractionDigits }).format(Number(value));
}

function formatMoney(value, currency = 'RUB') {
  if (value === null || value === undefined) return 'Не опубликован';
  try {
    return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: currency || 'RUB', maximumFractionDigits: 2 }).format(value);
  } catch {
    return `${formatNumber(value)} ${escapeHtml(currency || 'RUB')}`;
  }
}

function formatQuantity(quantity) {
  if (!quantity) return 'Нет данных';
  const unit = unitNames[quantity.unit] || quantity.raw_unit || quantity.unit || '';
  return `${formatNumber(quantity.value, 3)} ${escapeHtml(unit)}`.trim();
}

function present(value) {
  return value !== undefined && value !== null && value !== '' && (!Array.isArray(value) || value.length > 0);
}

async function checkHealth() {
  try {
    const response = await fetch('/api/health/ready', { signal: AbortSignal.timeout(3500) });
    if (!response.ok) throw new Error('not ready');
    els.serviceState.className = 'service-state is-online';
    els.serviceState.lastElementChild.textContent = 'Сервисы готовы';
  } catch {
    els.serviceState.className = 'service-state is-offline';
    els.serviceState.lastElementChild.textContent = 'Go API недоступен';
  }
}

function beginProgress() {
  clearInterval(progressTimer);
  let step = 0;
  const update = () => {
    const current = progressSteps[step % progressSteps.length];
    els.progressTitle.textContent = current[0];
    els.progressText.textContent = current[1];
    step += 1;
  };
  update();
  progressTimer = setInterval(update, 5500);
  els.progressPanel.classList.remove('is-hidden');
  els.errorPanel.classList.add('is-hidden');
  els.resultSection.classList.add('is-hidden');
  els.searchButton.disabled = true;
}

function finishProgress() {
  clearInterval(progressTimer);
  els.progressPanel.classList.add('is-hidden');
  els.searchButton.disabled = false;
  activeController = null;
}

function showError(message) {
  finishProgress();
  els.errorText.textContent = message;
  els.errorPanel.classList.remove('is-hidden');
}

async function requestJson(url, options = {}) {
  activeController?.abort();
  activeController = new AbortController();
  beginProgress();
  try {
    const response = await fetch(url, { ...options, signal: activeController.signal });
    const text = await response.text();
    let data;
    try { data = text ? JSON.parse(text) : {}; } catch { throw new Error(`Сервис вернул не JSON: ${text.slice(0, 180)}`); }
    if (!response.ok) throw new Error(data.detail || data.error || `HTTP ${response.status}`);
    finishProgress();
    renderResponse(data);
  } catch (error) {
    if (error.name === 'AbortError') {
      showError('Обработка остановлена пользователем.');
      return;
    }
    showError(error.message || 'Неизвестная ошибка');
  }
}

function searchTenders(event) {
  event?.preventDefault();
  const terms = els.query.value.split(',').map(value => value.trim()).filter(Boolean);
  if (!terms.length) return;
  const filters = {
    Text: terms,
    PurchaseStatuses: [1],
    Attachments: true,
    AllowForeignCurrency: false,
    PageNumber: 1,
  };
  const from = withMoscowTime(els.dateFrom.value);
  const to = withMoscowTime(els.dateTo.value, true);
  if (from) filters.DateTimeFrom = from;
  if (to) filters.DateTimeTo = to;
  requestJson('/api/v1/tenders/search-and-extract', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ limit: Number(els.limit.value), filters }),
  });
}

function openPurchase(id) {
  const purchaseId = String(id || els.purchaseId.value).trim();
  if (!purchaseId) {
    els.purchaseId.focus();
    return;
  }
  els.purchaseId.value = purchaseId;
  requestJson(`/api/v1/tenders/${encodeURIComponent(purchaseId)}/extract`, {
    method: 'POST', headers: { Accept: 'application/json' },
  });
}

function normalizeResponse(data) {
  if (Array.isArray(data.tenders)) return { totalFound: data.total_found ?? data.tenders.length, tenders: data.tenders };
  if (data && data.id) return { totalFound: 1, tenders: [data] };
  return { totalFound: data.total_found ?? 0, tenders: [] };
}

function countResult(tenders) {
  return tenders.reduce((acc, tender) => {
    const lots = Array.isArray(tender.lots) ? tender.lots : [];
    acc.lots += lots.length;
    lots.forEach(lot => {
      const materials = Array.isArray(lot.materials) ? lot.materials : [];
      acc.materials += materials.length;
      acc.priced += materials.filter(item => item.published_price?.unit_price != null || item.published_price?.total_price != null).length;
    });
    return acc;
  }, { lots: 0, materials: 0, priced: 0 });
}

function renderMetrics(totalFound, tenders) {
  const counts = countResult(tenders);
  const values = [
    [formatNumber(totalFound, 0), 'Найдено по фильтру'],
    [formatNumber(tenders.length, 0), 'Обработано закупок'],
    [formatNumber(counts.materials, 0), 'Позиций извлечено'],
    [formatNumber(counts.priced, 0), 'Позиций с ценой'],
  ];
  els.metrics.innerHTML = values.map(([value, label]) => `<div class="metric"><strong>${value}</strong><span>${label}</span></div>`).join('');
}

function renderResponse(data) {
  lastPayload = data;
  const { totalFound, tenders } = normalizeResponse(data);
  els.rawJson.textContent = JSON.stringify(data, null, 2);
  renderMetrics(totalFound, tenders);
  els.results.innerHTML = tenders.length
    ? tenders.map((tender, index) => renderTender(tender, index)).join('')
    : '<div class="detail-card"><strong>Подходящие закупки не вернулись.</strong><p class="empty">Измените период или поисковую фразу.</p></div>';
  bindResultActions();
  els.resultSection.classList.remove('is-hidden');
  els.errorPanel.classList.add('is-hidden');
  els.resultSection.scrollIntoView({ behavior: 'smooth', block: 'start' });
}

function renderTender(tender, tenderIndex) {
  const lots = Array.isArray(tender.lots) ? tender.lots : [];
  return `
    <article class="tender-card">
      <header class="tender-header">
        <div>
          <span class="tender-id">Закупка ${escapeHtml(tender.id || 'без ID')}</span>
          <h3>${escapeHtml(tender.name || 'Без названия')}</h3>
          ${tender.url ? `<a class="source-link" href="${escapeHtml(tender.url)}" target="_blank" rel="noreferrer">Открыть в Контур.Закупках</a>` : ''}
        </div>
        <div class="budget"><span>Бюджет заказчика</span><strong>${tender.budget ? formatMoney(tender.budget.amount, tender.budget.currency) : 'Не опубликован'}</strong></div>
      </header>
      ${lots.length ? lots.map((lot, lotIndex) => renderLot(lot, tenderIndex, lotIndex)).join('') : '<div class="lot empty">Лоты не найдены.</div>'}
    </article>`;
}

function renderLot(lot, tenderIndex, lotIndex) {
  const materials = Array.isArray(lot.materials) ? lot.materials : [];
  const key = `${tenderIndex}-${lotIndex}`;
  return `
    <section class="lot">
      <div class="lot-heading">
        <div><span class="lot-number">Лот ${escapeHtml(lot.number ?? lotIndex + 1)}</span><h4>${escapeHtml(lot.name || 'Без названия')}</h4></div>
        <div class="lot-badges">
          <span class="badge">${materials.length} поз.</span>
          ${lot.budget ? `<span class="badge">Бюджет: ${formatMoney(lot.budget.amount, lot.budget.currency)}</span>` : '<span class="badge">Бюджет не опубликован</span>'}
        </div>
      </div>
      ${renderMaterials(materials, key)}
      ${renderDetails(lot.logistics, lot.economics)}
    </section>`;
}

function renderMaterials(materials, key) {
  if (!materials.length) return '<div class="detail-card"><strong>Состав лота не извлечён</strong><p class="empty">В API и выбранных документах не найдено структурированных позиций.</p></div>';
  const visibleLimit = 25;
  const rows = materials.map((material, index) => renderMaterial(material, index >= visibleLimit)).join('');
  const more = materials.length > visibleLimit
    ? `<div class="more-row"><button class="more-button" type="button" data-expand="${key}" data-count="${materials.length - visibleLimit}">Показать ещё ${materials.length - visibleLimit}</button></div>`
    : '';
  return `<div class="materials-wrap" data-materials="${key}"><table class="materials-table"><thead><tr><th>Позиция</th><th>Характеристики</th><th>Количество</th><th>Опубликованная цена</th></tr></thead><tbody>${rows}</tbody></table>${more}</div>`;
}

function renderMaterial(material, extra) {
  const category = categoryNames[material.category] || material.category || '';
  return `<tr class="material-row${extra ? ' is-extra' : ''}">
    <td><span class="material-name">${escapeHtml(material.name || 'Без названия')}</span>${category ? `<span class="category">${escapeHtml(category)}</span>` : ''}</td>
    <td>${renderSpecification(material.specification, material.physical, material.packaging)}</td>
    <td>${formatQuantity(material.quantity)}</td>
    <td>${renderPrice(material.published_price)}</td>
  </tr>`;
}

function renderSpecification(specification, physical, packaging) {
  const specs = [];
  if (specification) {
    [['Марка', specification.mark], ['Бренд', specification.brand], ['Сорт', specification.grade], ['Порода', specification.wood_species], ['ГОСТ/ТУ', specification.standard], ['Толщина', specification.thickness], ['Формат', specification.format]]
      .forEach(([name, value]) => { if (present(value)) specs.push(`${name}: ${value}`); });
    (specification.dimensions || []).forEach(value => specs.push(`Размер: ${value}`));
  }
  if (physical?.weight_per_unit) specs.push(`Масса: ${physical.weight_per_unit.value} ${physical.weight_per_unit.unit || ''}`);
  if (physical?.volume_per_unit) specs.push(`Объём: ${physical.volume_per_unit.value} ${physical.volume_per_unit.unit || ''}`);
  if (packaging?.type) specs.push(`Упаковка: ${packaging.type}`);
  const chips = specs.length ? `<div class="spec-list">${specs.map(item => `<span class="spec-chip">${escapeHtml(item)}</span>`).join('')}</div>` : '';
  const characteristics = (specification?.characteristics || []).slice(0, 8);
  const list = characteristics.length ? `<ul class="characteristics">${characteristics.map(item => {
    const values = (item.values || []).map(value => `${value.value}${value.unit ? ` ${value.unit}` : ''}`).join(', ');
    return `<li>${escapeHtml(item.name)}: ${escapeHtml(values || item.instruction || '—')}</li>`;
  }).join('')}</ul>` : '';
  return chips || list ? `${chips}${list}` : '<span class="empty">Не указаны</span>';
}

function renderPrice(price) {
  if (!price) return '<span class="empty">Не указана</span>';
  const unit = price.unit_price != null ? `<span class="price-primary">${formatMoney(price.unit_price, price.currency)}</span>` : '';
  const total = price.total_price != null ? `<span class="price-secondary">Сумма: ${formatMoney(price.total_price, price.currency)}</span>` : '';
  const vat = price.vat ? `<span class="price-secondary">НДС: ${escapeHtml(price.vat)}</span>` : '';
  const source = price.source ? `<span class="price-source">Источник: ${escapeHtml(price.source)}</span>` : '';
  return unit || total || source ? `${unit}${total}${vat}${source}` : '<span class="empty">Не указана</span>';
}

function fact(label, value) {
  return present(value) ? `<div class="fact"><dt>${escapeHtml(label)}</dt><dd>${escapeHtml(value)}</dd></div>` : '';
}

function renderDetails(logistics, economics) {
  if (!logistics && !economics) return '';
  return `<div class="detail-grid">${logistics ? renderLogistics(logistics) : ''}${economics ? renderEconomics(economics) : ''}</div>`;
}

function renderLogistics(logistics) {
  const points = (logistics.delivery_points || []).map(point => `<div class="delivery-point"><strong>${escapeHtml(point.customer || 'Получатель не указан')}</strong><span>${escapeHtml(point.address || 'Адрес не указан')}</span>${point.instructions ? `<span>${escapeHtml(point.instructions)}</span>` : ''}</div>`).join('');
  const facts = [
    fact('Отгрузка', logistics.shipping_address), fact('Срок поставки', logistics.delivery_term),
    fact('График', logistics.delivery_schedule), fact('Вес', logistics.total_weight), fact('Объём', logistics.total_volume),
    fact('Транспорт', logistics.vehicle_type || logistics.transport_terms), fact('Рейсы', logistics.trip_count),
    fact('Погрузка', logistics.loading_terms), fact('Разгрузка', logistics.unloading_terms),
    fact('Ограничения', logistics.time_restrictions), fact('Документы качества', logistics.quality_documents),
  ].join('');
  return `<section class="detail-card"><h5>Логистика и поставка</h5>${points || '<p class="empty">Адрес не найден</p>'}${facts ? `<dl class="fact-list">${facts}</dl>` : ''}</section>`;
}

function renderEconomics(economics) {
  const payment = economics.payment || {};
  const securities = economics.securities || {};
  const costs = economics.published_costs || {};
  const securityText = Object.entries(securities).filter(([, value]) => value).map(([name, value]) => {
    const labels = { application: 'заявки', contract: 'контракта', delivery: 'поставки', service: 'услуг', warranty: 'гарантии' };
    const amount = value.amount != null ? formatMoney(value.amount, 'RUB') : '';
    const percent = value.percent != null ? `${formatNumber(value.percent)}%` : '';
    return `Обеспечение ${labels[name] || name}: ${[amount, percent].filter(Boolean).join(' / ')}`;
  }).join('; ');
  const publishedCosts = Object.entries(costs).filter(([, value]) => present(value)).map(([name, value]) => {
    const labels = { logistics: 'Логистика', loading: 'Погрузка', unloading: 'Разгрузка', insurance: 'Страхование', platform_commission: 'Комиссия площадки' };
    return `${labels[name] || name}: ${value}`;
  }).join('; ');
  const facts = [
    fact('Условия оплаты', payment.terms), fact('Аванс', payment.advance_payment_percent != null ? `${formatNumber(payment.advance_payment_percent)}%` : ''),
    fact('Отсрочка', payment.deferral), fact('Обеспечение', securityText), fact('Опубликованные расходы', publishedCosts),
    fact('Поддержка договора', economics.contract_support), fact('Штрафы', economics.penalties), fact('Гарантия', economics.warranty_terms),
  ].join('');
  return `<section class="detail-card"><h5>Условия и экономика</h5>${facts ? `<dl class="fact-list">${facts}</dl>` : '<p class="empty">Дополнительные условия не найдены</p>'}</section>`;
}

function bindResultActions() {
  document.querySelectorAll('[data-expand]').forEach(button => {
    button.addEventListener('click', () => {
      const container = document.querySelector(`[data-materials="${CSS.escape(button.dataset.expand)}"]`);
      const expanded = container.classList.toggle('is-expanded');
      button.textContent = expanded ? 'Свернуть список' : `Показать ещё ${button.dataset.count}`;
    });
  });
}

function downloadResult() {
  if (!lastPayload) return;
  const blob = new Blob([JSON.stringify(lastPayload, null, 2)], { type: 'application/json;charset=utf-8' });
  const link = document.createElement('a');
  link.href = URL.createObjectURL(blob);
  link.download = `tender-result-${new Date().toISOString().slice(0, 19).replaceAll(':', '-')}.json`;
  link.click();
  URL.revokeObjectURL(link.href);
}

els.searchForm.addEventListener('submit', searchTenders);
els.openById.addEventListener('click', () => openPurchase());
els.purchaseId.addEventListener('keydown', event => { if (event.key === 'Enter') openPurchase(); });
els.cancelButton.addEventListener('click', () => activeController?.abort());
els.downloadJson.addEventListener('click', downloadResult);
els.newSearch.addEventListener('click', () => {
  els.resultSection.classList.add('is-hidden');
  document.querySelector('.control-panel').scrollIntoView({ behavior: 'smooth' });
  els.query.focus();
});
document.querySelectorAll('[data-query]').forEach(button => button.addEventListener('click', () => {
  els.query.value = button.dataset.query;
  searchTenders();
}));
document.querySelectorAll('[data-purchase-id]').forEach(button => button.addEventListener('click', () => openPurchase(button.dataset.purchaseId)));

setDefaultDates();
checkHealth();
