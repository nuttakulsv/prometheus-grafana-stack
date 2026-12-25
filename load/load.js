// Steady traffic, so that the dashboards have something to show.
import http from 'k6/http';

export const options = {
  scenarios: { shop: { executor: 'constant-arrival-rate', rate: 10, timeUnit: '1s', duration: '8760h', preAllocatedVUs: 20, maxVUs: 100 } },
  discardResponseBodies: true,
};

export default function () {
  if (Math.random() < 0.7) http.get('http://shop:8080/products');
  else http.post('http://shop:8080/checkout');
}
