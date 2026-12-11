# Experiment B performance: B-REP3-20261116-r5

Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C0, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c1` or `libchain-c2`) for C1 and C2. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.

| config | op | target_tps | actual_send_tps | throughput_ok_tps | success_rate | avg_ms | p50_ms | p95_ms | p99_ms | max_ms | host_cpu_pct | gateway_cpu_pct | storage_cpu_pct | mem_peak_mb | failures |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| C0 | write | 10 | 10.0 | 10.0 | 100.0% | 4.7 | 4.5 | 6.7 | 8.0 | 12.5 | 4.8 | 2.2 | 1.4 | 309 | none |
| C0 | write | 100 | 100.0 | 100.0 | 100.0% | 2.1 | 1.9 | 3.5 | 5.4 | 13.4 | 8.8 | 7.6 | 5.8 | 354 | none |
| C0 | write | 500 | 500.0 | 500.0 | 100.0% | 1.8 | 1.5 | 3.1 | 5.7 | 33.7 | 20.8 | 25.8 | 21.1 | 436 | none |
| C0 | read | 10 | 10.0 | 10.0 | 100.0% | 2.2 | 2.0 | 3.4 | 4.1 | 5.2 | 4.4 | 1.8 | 1.1 | 417 | none |
| C0 | read | 100 | 100.0 | 100.0 | 100.0% | 1.3 | 1.1 | 2.1 | 3.5 | 6.7 | 7.7 | 7.9 | 3.0 | 435 | none |
| C0 | read | 500 | 500.0 | 500.0 | 100.0% | 0.8 | 0.7 | 1.2 | 2.9 | 25.2 | 16.6 | 24.3 | 8.0 | 446 | none |
| C1 | write | 10 | 10.0 | 10.0 | 100.0% | 484.3 | 485.1 | 934.3 | 941.0 | 947.1 | 11.1 | 6.1 | 14.7 | 1013 | none |
| C1 | write | 100 | 100.0 | 100.0 | 100.0% | 73.9 | 74.3 | 117.8 | 128.0 | 173.9 | 41.1 | 40.0 | 85.4 | 1292 | none |
| C1 | write | 500 | 296.5 | 251.7 | 84.9% | 5868.5 | 417.2 | 28993.4 | 30001.1 | 30009.9 | 57.2 | 68.7 | 114.8 | 3326 | dropped_iterations:12212, TIMEOUT:2065, NETWORK:625 |
| C1 | read | 10 | 10.0 | 10.0 | 100.0% | 5.4 | 5.2 | 7.4 | 9.0 | 26.2 | 8.7 | 3.5 | 8.1 | 2941 | none |
| C1 | read | 100 | 100.0 | 100.0 | 100.0% | 3.4 | 3.0 | 5.2 | 13.8 | 24.9 | 17.3 | 20.3 | 20.2 | 2439 | none |
| C1 | read | 500 | 500.0 | 500.0 | 100.0% | 5.1 | 3.5 | 14.5 | 26.2 | 56.1 | 49.7 | 77.4 | 70.5 | 2423 | none |
| C2 | write | 10 | 10.0 | 10.0 | 100.0% | 482.8 | 520.7 | 929.4 | 937.8 | 2022.4 | 10.1 | 5.3 | 12.9 | 982 | none |
| C2 | write | 100 | 100.0 | 100.0 | 100.0% | 73.0 | 73.3 | 116.5 | 125.0 | 2028.2 | 39.6 | 38.6 | 81.5 | 1269 | none |
| C2 | write | 500 | 302.2 | 254.3 | 84.1% | 5443.4 | 585.8 | 27460.9 | 30001.0 | 30016.2 | 56.9 | 68.2 | 114.3 | 3279 | dropped_iterations:11869, TIMEOUT:2255, NETWORK:619 |
| C2 | read | 10 | 10.0 | 10.0 | 100.0% | 5.2 | 4.8 | 7.8 | 10.7 | 11.8 | 8.2 | 3.3 | 6.8 | 2616 | none |
| C2 | read | 100 | 100.0 | 100.0 | 100.0% | 3.3 | 2.8 | 4.9 | 11.9 | 24.6 | 16.9 | 19.0 | 19.7 | 2449 | none |
| C2 | read | 500 | 500.0 | 500.0 | 100.0% | 5.0 | 3.5 | 13.8 | 25.6 | 65.4 | 50.3 | 77.1 | 72.2 | 2385 | none |

