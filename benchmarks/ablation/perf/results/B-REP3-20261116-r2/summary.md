# Experiment B performance: B-REP3-20261116-r2

Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C0, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c1` or `libchain-c2`) for C1 and C2. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.

| config | op | target_tps | actual_send_tps | throughput_ok_tps | success_rate | avg_ms | p50_ms | p95_ms | p99_ms | max_ms | host_cpu_pct | gateway_cpu_pct | storage_cpu_pct | mem_peak_mb | failures |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| C0 | write | 10 | 10.0 | 10.0 | 100.0% | 5.0 | 4.9 | 7.4 | 8.5 | 15.9 | 5.7 | 2.5 | 1.6 | 307 | none |
| C0 | write | 100 | 100.0 | 100.0 | 100.0% | 2.1 | 1.9 | 3.5 | 5.7 | 21.7 | 9.1 | 7.8 | 6.0 | 351 | none |
| C0 | write | 500 | 500.0 | 500.0 | 100.0% | 1.8 | 1.5 | 3.1 | 5.1 | 28.3 | 21.2 | 25.3 | 21.1 | 437 | none |
| C0 | read | 10 | 10.0 | 10.0 | 100.0% | 2.6 | 2.6 | 4.0 | 4.8 | 5.5 | 5.4 | 2.2 | 1.3 | 416 | none |
| C0 | read | 100 | 100.0 | 100.0 | 100.0% | 1.3 | 1.2 | 2.1 | 3.3 | 9.6 | 8.5 | 8.9 | 3.2 | 436 | none |
| C0 | read | 500 | 500.0 | 500.0 | 100.0% | 0.8 | 0.7 | 1.3 | 3.3 | 20.9 | 16.5 | 24.3 | 7.9 | 441 | none |
| C1 | write | 10 | 10.0 | 10.0 | 100.0% | 486.0 | 522.7 | 934.8 | 940.5 | 2029.1 | 11.1 | 5.9 | 14.6 | 987 | none |
| C1 | write | 100 | 100.0 | 100.0 | 100.0% | 72.0 | 72.3 | 115.5 | 124.0 | 2022.7 | 39.4 | 38.5 | 81.1 | 1277 | none |
| C1 | write | 500 | 308.2 | 262.9 | 85.3% | 5614.3 | 397.4 | 28977.9 | 30001.2 | 30036.6 | 56.2 | 68.3 | 111.5 | 3172 | dropped_iterations:11508, TIMEOUT:1962, NETWORK:759 |
| C1 | read | 10 | 10.0 | 10.0 | 100.0% | 5.8 | 5.8 | 7.8 | 8.7 | 9.3 | 9.0 | 4.1 | 8.6 | 2872 | none |
| C1 | read | 100 | 100.0 | 100.0 | 100.0% | 3.3 | 3.0 | 4.8 | 7.9 | 16.1 | 17.3 | 20.2 | 20.2 | 2479 | none |
| C1 | read | 500 | 500.0 | 500.0 | 100.0% | 4.6 | 3.3 | 11.4 | 24.9 | 55.9 | 49.0 | 74.8 | 70.3 | 2372 | none |
| C2 | write | 10 | 10.0 | 10.0 | 100.0% | 481.7 | 484.0 | 932.4 | 937.6 | 945.6 | 11.0 | 6.2 | 14.6 | 1003 | none |
| C2 | write | 100 | 100.0 | 100.0 | 100.0% | 73.0 | 73.6 | 116.2 | 127.0 | 291.6 | 40.4 | 39.4 | 83.3 | 1273 | none |
| C2 | write | 500 | 303.9 | 259.1 | 85.3% | 5545.0 | 442.3 | 28882.6 | 30001.1 | 30015.4 | 60.9 | 73.9 | 122.9 | 3142 | dropped_iterations:11766, TIMEOUT:2089, NETWORK:598 |
| C2 | read | 10 | 10.0 | 10.0 | 100.0% | 5.4 | 5.3 | 7.4 | 8.9 | 11.9 | 8.6 | 3.7 | 7.7 | 2759 | none |
| C2 | read | 100 | 100.0 | 100.0 | 100.0% | 3.3 | 2.9 | 5.0 | 11.5 | 23.9 | 16.8 | 19.2 | 20.0 | 2478 | none |
| C2 | read | 500 | 500.0 | 500.0 | 100.0% | 4.9 | 3.4 | 12.9 | 26.3 | 51.4 | 49.1 | 75.7 | 70.1 | 2374 | none |

