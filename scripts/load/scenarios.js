// k6-сценарии нагрузочного теста (мастер-план §16). Запуск — только через scripts/load_test.sh.
// Переменные окружения: SCENARIO=A|B|C|D, BASE, TOKEN, PORTFOLIO, VUS, DURATION.
//   A — GET /api/v1/goals (список целей пользователя, 20 записей)
//   B — GET /api/v1/portfolios/{id} (портфель с суммой по 20 взносам)
//   C — POST /api/v1/projections (Go → Rust), ротация 8 наборов параметров
//   D — отказ Rust: C и A параллельно при остановленном calculation-rust
import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';

const BASE = __ENV.BASE;
const VUS = Number(__ENV.VUS || 10);
const DURATION = __ENV.DURATION || '60s';
const SCENARIO = __ENV.SCENARIO;

const params = {
  headers: {
    Authorization: `Bearer ${__ENV.TOKEN}`,
    'Content-Type': 'application/json',
    Accept: 'application/json',
  },
  timeout: '10s',
};

// Фиксированные наборы: деньги — строки, ставка — строка (контракт §5).
const projections = [
  { initial_amount: '1500.00', periodic_contribution: '3000.00', months: 36, annual_rate_percent: '6.0000' },
  { initial_amount: '0.00', periodic_contribution: '500.00', months: 12, annual_rate_percent: '4.5000' },
  { initial_amount: '10000.00', periodic_contribution: '0.00', months: 60, annual_rate_percent: '7.2500' },
  { initial_amount: '250.50', periodic_contribution: '1000.00', months: 120, annual_rate_percent: '5.0000' },
  { initial_amount: '50000.00', periodic_contribution: '2500.00', months: 240, annual_rate_percent: '8.0000' },
  { initial_amount: '1.00', periodic_contribution: '1.00', months: 1, annual_rate_percent: '0.0000' },
  { initial_amount: '99999.99', periodic_contribution: '10000.00', months: 360, annual_rate_percent: '12.0000' },
  { initial_amount: '3000.00', periodic_contribution: '1500.00', months: 24, annual_rate_percent: '-2.0000' },
].map((p) => JSON.stringify(p));

const statusCount = new Counter('status_count');

function record(res, name) {
  statusCount.add(1, { name, status: String(res.status) });
}

export function goals() {
  const res = http.get(`${BASE}/api/v1/goals`, { ...params, tags: { name: 'A_goals' } });
  record(res, 'A_goals');
  check(res, { 'A: 200': (r) => r.status === 200 });
}

export function portfolio() {
  const res = http.get(`${BASE}/api/v1/portfolios/${__ENV.PORTFOLIO}`, { ...params, tags: { name: 'B_portfolio' } });
  record(res, 'B_portfolio');
  check(res, { 'B: 200': (r) => r.status === 200 });
}

export function projection() {
  const body = projections[(__VU + __ITER) % projections.length];
  const res = http.post(`${BASE}/api/v1/projections`, body, { ...params, tags: { name: 'C_projection' } });
  record(res, 'C_projection');
  if (SCENARIO === 'D') {
    check(res, {
      'D: 503 CALCULATION_UNAVAILABLE': (r) => r.status === 503 && r.json('error.code') === 'CALCULATION_UNAVAILABLE',
    });
  } else {
    check(res, { 'C: 200': (r) => r.status === 200 });
  }
}

const constant = (exec) => ({ executor: 'constant-vus', vus: VUS, duration: DURATION, exec });

const scenarios = {
  A: { A_goals: constant('goals') },
  B: { B_portfolio: constant('portfolio') },
  C: { C_projection: constant('projection') },
  D: { D_projection: constant('projection'), D_goals: constant('goals') },
}[SCENARIO];

if (!scenarios) {
  throw new Error(`SCENARIO должен быть A|B|C|D, получено: ${SCENARIO}`);
}

// Пороговые значения с заведомо мягкими границами нужны только для того, чтобы
// summary содержал разбивку по сценариям и кодам ответа; результат оценивается в README.
const requestNames = { A: ['A_goals'], B: ['B_portfolio'], C: ['C_projection'], D: ['C_projection', 'A_goals'] }[SCENARIO];
const thresholds = {};
for (const name of Object.keys(scenarios)) {
  thresholds[`http_req_duration{scenario:${name}}`] = ['max>=0'];
  thresholds[`http_req_failed{scenario:${name}}`] = ['rate>=0'];
  thresholds[`checks{scenario:${name}}`] = ['rate>=0'];
  thresholds[`http_reqs{scenario:${name}}`] = ['count>=0'];
}
for (const name of requestNames) {
  for (const s of ['200', '401', '429', '500', '503', '0']) {
    thresholds[`status_count{name:${name},status:${s}}`] = ['count>=0'];
  }
}

export const options = {
  scenarios,
  thresholds,
  summaryTrendStats: ['min', 'med', 'avg', 'p(95)', 'p(99)', 'max', 'count'],
  discardResponseBodies: false,
  noConnectionReuse: false,
};
