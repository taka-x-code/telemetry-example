import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 100,            // number of virtual users
  duration: '60s',    // test duration
};

const BASE_URL = 'http://localhost:8081';

function safeJsonParse(res) {
  try {
    return res.json();
  } catch (e) {
    return null; // fallback if body is not JSON
  }
}

export default function () {
  // Products
  let res = http.get(`${BASE_URL}/products`);
  check(res, { 'GET /products status is 200': (r) => r.status === 200 });

  res = http.get(`${BASE_URL}/products/detail?id=123`);
  check(res, { 'GET /products/detail status is 200': (r) => r.status === 200 });

  // Invoice
  res = http.post(`${BASE_URL}/invoice/create`, JSON.stringify({ items: ["item1","item2"] }), {
    headers: { 'Content-Type': 'application/json' },
  });
  check(res, { 'POST /invoice/create status is 200': (r) => r.status === 200 });
  const invoice = safeJsonParse(res);
  const invoiceID = invoice?.id || "test-id";

  res = http.get(`${BASE_URL}/invoice/check?id=${invoiceID}`);
  check(res, { 'GET /invoice/check status is 200': (r) => r.status === 200 });

  // Checkout
  res = http.post(`${BASE_URL}/checkout/item`, JSON.stringify({ invoice_id: invoiceID, product: "item1" }), {
    headers: { 'Content-Type': 'application/json' },
  });
  check(res, { 'POST /checkout/item status is 200': (r) => r.status === 200 });

  res = http.get(`${BASE_URL}/checkout/status?id=${invoiceID}`);
  check(res, { 'GET /checkout/status status is 200': (r) => r.status === 200 });

  // Payment
  res = http.post(`${BASE_URL}/payment/make`, JSON.stringify({
    invoice_id: invoiceID,
    gateway: "bank",
    amount: 100.0,
    currency: "USD",
    reference_id: "ref123",
  }), {
    headers: { 'Content-Type': 'application/json' },
  });
  check(res, { 'POST /payment/make status is 200': (r) => r.status === 200 });
  const payment = safeJsonParse(res);
  const paymentID = payment?.id || "test-payment";

  res = http.get(`${BASE_URL}/payment/status?id=${paymentID}`);
  check(res, { 'GET /payment/status status is 200': (r) => r.status === 200 });

  sleep(1);
}

