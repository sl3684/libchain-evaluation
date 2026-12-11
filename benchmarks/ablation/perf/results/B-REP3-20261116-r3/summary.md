# Experiment B performance: B-REP3-20261116-r3

Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C0, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c1` or `libchain-c2`) for C1 and C2. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.

| config | op | target_tps | actual_send_tps | throughput_ok_tps | success_rate | avg_ms | p50_ms | p95_ms | p99_ms | max_ms | host_cpu_pct | gateway_cpu_pct | storage_cpu_pct | mem_peak_mb | failures |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| C0 | write | 10 | 10.0 | 10.0 | 100.0% | 4.7 | 4.5 | 7.0 | 7.9 | 10.8 | 5.5 | 2.5 | 1.7 | 309 | none |
| C0 | write | 100 | 100.0 | 100.0 | 100.0% | 2.1 | 1.9 | 3.5 | 4.9 | 28.1 | 9.3 | 7.9 | 6.2 | 354 | none |
| C0 | write | 500 | 500.0 | 500.0 | 100.0% | 1.7 | 1.5 | 3.1 | 4.5 | 22.0 | 21.5 | 25.1 | 20.9 | 423 | none |
| C0 | read | 10 | 10.0 | 10.0 | 100.0% | 2.8 | 2.7 | 4.2 | 5.1 | 8.9 | 5.6 | 2.3 | 1.4 | 416 | none |
| C0 | read | 100 | 100.0 | 100.0 | 100.0% | 1.3 | 1.1 | 2.1 | 4.1 | 9.5 | 8.4 | 8.5 | 3.2 | 434 | none |
| C0 | read | 500 | 500.0 | 500.0 | 100.0% | 0.8 | 0.7 | 1.3 | 2.8 | 20.6 | 16.5 | 24.4 | 8.0 | 498 | none |
| C1 | write | 10 | 10.0 | 10.0 | 100.0% | 483.1 | 482.7 | 933.5 | 939.6 | 943.6 | 10.9 | 5.9 | 14.2 | 986 | none |
| C1 | write | 100 | 100.0 | 100.0 | 100.0% | 72.5 | 72.9 | 116.2 | 123.6 | 2031.7 | 40.0 | 39.3 | 82.2 | 1265 | none |
| C1 | write | 500 | 301.4 | 256.8 | 85.2% | 5752.6 | 507.0 | 27596.5 | 30001.0 | 30022.7 | 56.3 | 67.8 | 111.8 | 3214 | dropped_iterations:11917, TIMEOUT:1889, NETWORK:789 |
| C1 | read | 10 | 10.0 | 10.0 | 100.0% | 5.6 | 5.6 | 7.4 | 8.2 | 9.2 | 8.8 | 3.8 | 8.3 | 2640 | none |
| C1 | read | 100 | 100.0 | 100.0 | 100.0% | 3.4 | 2.9 | 5.0 | 13.0 | 26.1 | 17.0 | 19.6 | 20.1 | 2398 | none |
| C1 | read | 500 | 500.0 | 500.0 | 100.0% | 5.7 | 3.5 | 15.3 | 42.0 | 182.5 | 49.5 | 78.1 | 69.3 | 2334 | none |
| C2 | write | 10 | 10.0 | 10.0 | 100.0% | 481.9 | 473.7 | 928.4 | 936.2 | 2019.6 | 10.9 | 5.8 | 14.0 | 988 | none |
| C2 | write | 100 | 100.0 | 100.0 | 100.0% | 73.8 | 74.0 | 117.4 | 128.1 | 2025.9 | 40.4 | 39.4 | 83.6 | 1276 | none |
| C2 | write | 500 | 307.8 | 262.6 | 85.3% | 5771.2 | 402.5 | 28466.6 | 30001.0 | 30006.2 | 60.2 | 73.0 | 121.9 | 3121 | dropped_iterations:11530, TIMEOUT:1782, NETWORK:929 |
| C2 | read | 10 | 10.0 | 10.0 | 100.0% | 5.8 | 5.7 | 7.9 | 9.1 | 10.8 | 8.9 | 4.1 | 8.6 | 2542 | none |
| C2 | read | 100 | 100.0 | 100.0 | 100.0% | 3.4 | 3.0 | 5.0 | 10.2 | 34.1 | 17.1 | 19.7 | 20.3 | 2439 | none |
| C2 | read | 500 | 500.0 | 500.0 | 100.0% | 5.2 | 3.4 | 15.3 | 36.7 | 81.5 | 48.9 | 75.7 | 70.1 | 2365 | none |

