# เมื่อมีแจ้งเตือน ให้ทำอะไร

ทุกข้อความแจ้งเตือนมีลิงก์มาที่หัวข้อของตัวเองในหน้านี้ ใช้ในงานจริงแล้วเจออะไรใหม่ ให้เติมลงไป

## ErrorBudgetBurning

ใช้กับ `ErrorBudgetBurningFast` และ `ErrorBudgetBurningSlowly`

**ความหมาย** ผู้ใช้เจอข้อผิดพลาดมากพอที่เป้า 99.5% ของเดือนนี้จะไม่ถึง

1. เปิดหน้า "บริการ" ดูกราฟ "ผิดพลาดแยกตามเส้นทาง" ว่าพังเส้นทางเดียวหรือทั้งหมด
2. กดจุดบนกราฟ "เวลาตอบ" เพื่อเปิด trace ช่วงสีแดงอันในสุดคือต้นเหตุ
3. จาก trace กดดู log ของคำขอนั้น
4. เพิ่งปล่อยรุ่นใหม่หรือเปล่า ถ้าใช่ ย้อนกลับก่อน แล้วค่อยหาสาเหตุ

ถ้าเป็นแบบ `Fast` ให้ทำทันที แบบ `Slowly` ทำในเวลางานได้

## SlowRequests

1. เทียบ p50 กับ p95 ถ้า p50 ปกติ แปลว่าช้าเฉพาะบางคำขอ เปิด trace ของจุดที่สูงสุด
2. ดูหน้า "เครื่องและ container" ว่า CPU หรือดิสก์เต็มไหม
3. ถ้าช้าที่บริการปลายทาง ให้ดูแจ้งเตือนของบริการนั้น

## TargetDown

Prometheus ดึงข้อมูลไม่ได้ อาจเป็นบริการล่ม หรือแค่ `/metrics` ใช้ไม่ได้

1. `docker compose ps` ดูว่ารันอยู่ไหม
2. `docker compose logs --tail 50 ชื่อบริการ`
3. ดูสาเหตุที่ <http://localhost:9090/targets>

## ProbeFailed

เรียกจากภายนอกไม่ได้ ถ้า `TargetDown` ไม่ดังด้วย ให้สงสัย DNS, proxy หรือใบรับรองก่อน

## CertificateExpiresSoon

ต่ออายุใบรับรอง ถ้าใช้ certbot ลอง `certbot renew --dry-run` เพื่อดูว่าทำไมไม่ต่อเอง

## DiskFillingUp

พื้นที่เหลือไม่ถึง 20% และแนวโน้ม 6 ชั่วโมงล่าสุดจะเต็มภายใน 1 วัน

1. `du -xh / --max-depth=2 | sort -h | tail -20` หาว่าอะไรใหญ่
2. `docker system df` ถ้าเป็น image เก่า ใช้ `docker image prune -a` คำสั่งนี้ลบ image ที่ไม่ได้ใช้ ไม่ลบข้อมูลใน volume
3. ถ้าเป็น Prometheus ลด `PROMETHEUS_MAX_SIZE` ใน `.env`

## MemoryLow

1. ดูกราฟ "แรมของแต่ละ container" ว่าตัวไหนโตขึ้นเรื่อย ๆ
2. `dmesg | grep -i "out of memory"` ดูว่าเคยโดนปิดไปแล้วหรือยัง

## CPUBusy

CPU สูงอย่างเดียวไม่ใช่ปัญหา ถ้าหน้า "บริการ" ยังตอบเร็ว ให้จดไว้วางแผนขยายเครื่อง

## ContainerRestarting

1. `docker compose logs --tail 100 ชื่อบริการ` อ่านบรรทัดก่อนเริ่มใหม่
2. `docker inspect -f '{{.State.OOMKilled}} {{.State.ExitCode}}' ชื่อ-container`

## AlertsNotDelivered

Alertmanager ส่งข้อความออกไม่ได้ แปลว่าแจ้งเตือนอื่นก็อาจไม่ถึงคุณ

1. `docker compose logs --tail 50 alertmanager alertmanager-line`
2. โควตา LINE หมดหรือเปล่า ดู `line_quota_used` เทียบ `line_quota_limit`

แจ้งเตือนนี้ส่งทางเดียวกับที่เสีย ถ้าใช้งานจริงให้เพิ่มช่องทางที่สอง เช่นอีเมล
