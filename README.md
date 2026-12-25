# Prometheus + Grafana พร้อมใช้ ครบ metrics, logs, traces

[![ci](https://github.com/nuttakulsv/prometheus-grafana-stack/actions/workflows/ci.yml/badge.svg)](https://github.com/nuttakulsv/prometheus-grafana-stack/actions/workflows/ci.yml)
[English](README.en.md)

ชุดดูแลระบบสำหรับเซิร์ฟเวอร์ที่ใช้ Docker Compose มีแดชบอร์ด กฎแจ้งเตือน คู่มือแก้ปัญหา และแอปตัวอย่างที่พังให้ดูได้จริง แจ้งเตือนเข้า LINE ได้

![แดชบอร์ดบริการตอนเกิดเหตุ อัตราผิดพลาดพุ่ง โควตาถูกใช้เร็ว และ log ของคำขอที่พัง](docs/services.webp)

## เริ่มใช้

```sh
git clone https://github.com/nuttakulsv/prometheus-grafana-stack && cd prometheus-grafana-stack
./setup.sh
docker compose up -d
```

เปิด <http://localhost:3000> ล็อกอินเป็น `admin` รหัสผ่านอยู่ใน `.env` บรรทัด `GRAFANA_PASSWORD`

## ลองทำให้พัง

แอปตัวอย่างคือร้านค้าเล็ก ๆ `shop` ที่เรียก `payment` มีคนซื้อของตลอดเวลา สั่งให้การจ่ายเงินพลาด 60%

```sh
curl -X POST 'localhost:8082/chaos?errors=60'
```

แล้วไล่ดูแบบเดียวกับตอนเกิดเหตุจริง

1. กราฟ "คำขอแยกตามรหัสตอบ" เริ่มมีสีแดง
2. อีกไม่กี่นาที `ErrorBudgetBurningFast` ดังที่ <http://localhost:9093> และเข้า LINE ถ้าเปิดไว้
3. กดจุดบนกราฟ "เวลาตอบ" จะเปิด trace เห็นว่าช้าหรือพังที่บริการไหน
4. จาก trace กดต่อไปที่ log ของคำขอนั้นได้เลย

สั่งให้หายด้วย `curl -X POST 'localhost:8082/chaos?errors=0'` ถ้าอยากลองแบบช้า ใช้ `latency=800`

## มีอะไรบ้าง

| | หน้าที่ |
|---|---|
| Prometheus | เก็บ metrics และตัดสินว่าเมื่อไรควรเตือน |
| Alertmanager + [alertmanager-line](https://github.com/nuttakulsv/alertmanager-line) | รวมแจ้งเตือนแล้วส่งเข้า LINE |
| Loki | เก็บ log ของทุก container 7 วัน |
| Tempo | เก็บ trace และวาดแผนที่ว่าใครเรียกใคร |
| Alloy | รับ trace จากแอป และเก็บ log จาก Docker |
| node-exporter, cAdvisor | CPU แรม ดิสก์ ของเครื่องและของแต่ละ container |
| blackbox | ลองเปิดเว็บจากภายนอก และเตือนก่อนใบรับรองหมดอายุ |

ทุก image ระบุรุ่นไว้ตายตัว ทั้งชุดรวมแอปตัวอย่างใช้แรมราว 650 MB ตอนเพิ่งเปิด (วัดใน CI) และจะเพิ่มตามปริมาณข้อมูล

## แจ้งเตือนเมื่อผู้ใช้เดือดร้อน

หลายชุดตัวอย่างเตือนเมื่อ CPU เกิน 80% ซึ่งมักปลุกคนตอนที่ไม่มีใครเดือดร้อน ชุดนี้ตั้งเป้าว่าคำขอต้องสำเร็จ 99.5% ใน 30 วัน แล้วดูว่าโควตาความผิดพลาดหมดเร็วแค่ไหน ตาม[วิธีของ Google SRE](https://sre.google/workbook/alerting-on-slos/)

| แจ้งเตือน | ดังเมื่อ |
|---|---|
| `ErrorBudgetBurningFast` | โควตาทั้งเดือนจะหมดใน 2 วัน ต้องแก้ตอนนี้ |
| `ErrorBudgetBurningSlowly` | จะหมดใน 5 วัน แก้ในเวลางานได้ |
| `SlowRequests` | คำขอที่ช้าสุด 5% ใช้เวลาเกินครึ่งวินาที |
| `TargetDown` `ProbeFailed` `CertificateExpiresSoon` | บริการหรือเว็บเข้าไม่ได้ ใบรับรองใกล้หมด |
| `DiskFillingUp` | ดิสก์เหลือน้อย และแนวโน้มจะเต็มใน 1 วัน |
| `MemoryLow` `CPUBusy` `ContainerRestarting` | เครื่องหรือ container มีปัญหา |
| `AlertsNotDelivered` | ส่งแจ้งเตือนออกไปไม่ได้ |

ทุกอันมีลิงก์ไป[คู่มือ](docs/runbooks.md)ว่าต้องทำอะไร และกฎสำคัญมี unit test ใน `test/rules.yml`

เปลี่ยนเป้าหมายได้โดยแก้ `0.005` ใน `prometheus/rules/slo.yml` และในแดชบอร์ด

## ใส่บริการของคุณ

1. ให้แอปมี `/metrics` ที่มี histogram ชื่อ `http_request_duration_seconds` พร้อม label `route` `method` `code` ไลบรารีของ Prometheus มีครบแทบทุกภาษา ตัวอย่างใน Go ดูที่ [`app/main.go`](app/main.go)
2. ต่อแอปเข้า network ชื่อ `prometheus-grafana-stack_apps` แล้วเพิ่มใน `prometheus/prometheus.yml` ใต้ `job_name: app`
3. ส่ง trace ด้วย OpenTelemetry โดยตั้ง `OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318`
4. เขียน log เป็น JSON ที่มี `level` และ `trace_id` เพื่อให้กดข้ามจาก trace มาหา log ได้ Alloy เก็บ log เฉพาะ container ในโปรเจกต์นี้ ถ้าแอปอยู่โปรเจกต์อื่นให้แก้ `filter` ใน `alloy/config.alloy`

## เปิดแจ้งเตือน LINE

ใส่ใน `.env` สามบรรทัด วิธีขอ token และหา ID ของกลุ่มอยู่ใน [alertmanager-line](https://github.com/nuttakulsv/alertmanager-line)

```sh
COMPOSE_PROFILES=line
LINE_CHANNEL_ACCESS_TOKEN=...
LINE_TO=C...
```

แล้วรัน `docker compose up -d` อีกครั้ง

## ก่อนใช้งานจริง

- พอร์ตทั้งหมดเปิดแค่ในเครื่องตัวเอง ถ้าจะเข้าจากที่อื่นให้ใช้ SSH tunnel, VPN หรือ reverse proxy ที่มี HTTPS วางหน้า Grafana
- Prometheus ไม่มีรหัสผ่าน และแอปใน network `apps` ติดต่อมันได้ แอปที่ถูกเจาะจึงส่ง metrics ปลอมได้ อย่าเอาโปรแกรมที่ไม่ไว้ใจมาต่อ network นี้
- cAdvisor รันแบบ `privileged` เพราะต้องอ่านข้อมูลของทุก container ถ้ารับไม่ได้ให้ลบออก จะเสียแค่กราฟราย container ส่วน Alloy ไม่ได้แตะ Docker socket ตรง ๆ แต่ผ่านตัวกรองที่ให้อ่านอย่างเดียว
- Prometheus เก็บ 30 วันหรือ 10 GB แล้วแต่อย่างไหนถึงก่อน ปรับได้ที่ `PROMETHEUS_RETENTION` และ `PROMETHEUS_MAX_SIZE`
- ชุดนี้รันบนเครื่องเดียว ถ้าเครื่องดับ แจ้งเตือนก็ดับด้วย ควรมีบริการภายนอกคอยเช็กเครื่องนี้อีกชั้น

## ทดสอบ

ทุกครั้งที่ push CI จะเปิดทั้งชุด ทำให้ `payment` พัง แล้วไล่ตามเหตุการณ์ไปจนสุด แจ้งเตือนต้องไปถึง LINE จำลอง จุดบนกราฟต้องพาไปเจอ trace ที่มีทั้งสองบริการ trace ต้องพาไปเจอ log และทุกช่องในแดชบอร์ดต้องมีข้อมูล ดูใน [`test/e2e.py`](test/e2e.py)

## ที่เกี่ยวข้อง

- [alertmanager-line](https://github.com/nuttakulsv/alertmanager-line) ใช้แทน LINE Notify ที่ปิดไปแล้ว
- [pm25-thailand](https://github.com/nuttakulsv/pm25-thailand) InfluxDB, Telegraf และ Grafana กับข้อมูลฝุ่นจริงของไทย
- [influxdb-grafana-stack](https://github.com/nuttakulsv/influxdb-grafana-stack) สำหรับเซนเซอร์ ESP32/MQTT และเก็บค่าระยะยาว

MIT
