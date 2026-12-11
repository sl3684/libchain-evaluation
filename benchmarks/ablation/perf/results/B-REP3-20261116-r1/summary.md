# Experiment B performance: B-REP3-20261116-r1

Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C0, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c1` or `libchain-c2`) for C1 and C2. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.

| config | op | target_tps | actual_send_tps | throughput_ok_tps | success_rate | avg_ms | p50_ms | p95_ms | p99_ms | max_ms | host_cpu_pct | gateway_cpu_pct | storage_cpu_pct | mem_peak_mb | failures |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| C0 | write | 10 | 10.0 | 10.0 | 100.0% | 5.1 | 5.0 | 7.5 | 8.5 | 9.9 | 5.8 | 2.5 | 1.7 | 306 | none |
| C0 | write | 100 | 100.0 | 100.0 | 100.0% | 2.1 | 1.9 | 3.5 | 5.9 | 13.2 | 9.2 | 7.6 | 5.9 | 351 | none |
| C0 | write | 500 | 500.0 | 500.0 | 100.0% | 1.7 | 1.5 | 3.1 | 4.8 | 59.1 | 20.0 | 25.2 | 21.0 | 424 | none |
| C0 | read | 10 | 10.0 | 10.0 | 100.0% | 2.5 | 2.3 | 4.0 | 4.9 | 7.3 | 5.3 | 2.1 | 1.2 | 413 | none |
| C0 | read | 100 | 100.0 | 100.0 | 100.0% | 1.3 | 1.2 | 2.1 | 5.0 | 10.3 | 8.5 | 8.9 | 3.3 | 431 | none |
| C0 | read | 500 | 500.0 | 500.0 | 100.0% | 0.9 | 0.7 | 1.5 | 6.3 | 37.3 | 18.4 | 24.5 | 8.2 | 445 | none |
| C1 | write | 10 | 10.0 | 10.0 | 100.0% | 484.5 | 511.9 | 933.6 | 938.6 | 2033.4 | 11.0 | 5.9 | 14.7 | 993 | none |
| C1 | write | 100 | 100.0 | 100.0 | 100.0% | 73.4 | 73.5 | 117.4 | 126.8 | 2027.2 | 40.3 | 38.8 | 83.4 | 1277 | none |
| C1 | write | 500 | 304.6 | 261.5 | 85.8% | 5553.9 | 436.1 | 29698.0 | 30001.1 | 30008.1 | 62.7 | 76.7 | 127.0 | 3437 | dropped_iterations:11723, TIMEOUT:2105, NETWORK:484 |
| C1 | read | 10 | 10.0 | 10.0 | 100.0% | 5.2 | 5.0 | 7.3 | 8.1 | 9.7 | 8.5 | 3.5 | 8.2 | 2725 | none |
| C1 | read | 100 | 100.0 | 100.0 | 100.0% | 3.3 | 2.9 | 5.0 | 10.4 | 21.2 | 17.2 | 19.4 | 20.4 | 2485 | none |
| C1 | read | 500 | 500.0 | 500.0 | 100.0% | 4.3 | 3.3 | 10.4 | 21.6 | 50.7 | 48.7 | 74.6 | 69.7 | 2486 | none |
| C2 | write | 10 | 10.0 | 10.0 | 100.0% | 482.9 | 483.2 | 933.4 | 939.0 | 941.9 | 11.2 | 6.3 | 15.1 | 993 | none |
| C2 | write | 100 | 100.0 | 100.0 | 100.0% | 73.5 | 73.6 | 117.3 | 128.5 | 2040.3 | 39.9 | 38.5 | 82.1 | 1287 | none |
| C2 | write | 500 | 304.3 | 260.6 | 85.7% | 5840.8 | 504.4 | 27915.2 | 30001.0 | 30011.7 | 58.4 | 70.3 | 117.1 | 3110 | dropped_iterations:11745, TIMEOUT:1713, NETWORK:903 |
| C2 | read | 10 | 10.0 | 10.0 | 100.0% | 5.7 | 5.7 | 7.8 | 8.8 | 11.1 | 8.9 | 4.1 | 8.8 | 2854 | none |
| C2 | read | 100 | 100.0 | 100.0 | 100.0% | 3.3 | 2.9 | 4.9 | 12.4 | 20.2 | 17.1 | 20.0 | 20.0 | 2399 | none |
| C2 | read | 500 | 500.0 | 500.0 | 100.0% | 4.5 | 3.3 | 10.8 | 23.0 | 55.0 | 49.0 | 75.3 | 70.5 | 2358 | none |

