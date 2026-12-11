# Experiment B performance: B-REP3-20261116-r4

Latency is k6 `http_req_duration` in milliseconds (all completed requests). CPU is the mean over 1-second samples: host CPU is 0–100% of all cores; gateway and storage CPU use Docker’s scale (100% = one core). Storage CPU is MongoDB for C0, or the four peers, the orderer and the chaincode containers of that configuration (`libchain-c1` or `libchain-c2`) for C1 and C2. p99 is blank for runs made before 2026-11-15, when k6 did not yet record it. Memory peak is gateway RSS plus those storage containers. `dropped_iterations` are requests k6 could not start for lack of VUs.

| config | op | target_tps | actual_send_tps | throughput_ok_tps | success_rate | avg_ms | p50_ms | p95_ms | p99_ms | max_ms | host_cpu_pct | gateway_cpu_pct | storage_cpu_pct | mem_peak_mb | failures |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| C0 | write | 10 | 10.0 | 10.0 | 100.0% | 5.4 | 5.4 | 7.6 | 9.5 | 14.0 | 5.9 | 2.7 | 1.7 | 308 | none |
| C0 | write | 100 | 100.0 | 100.0 | 100.0% | 2.2 | 2.0 | 3.6 | 5.5 | 12.9 | 9.3 | 8.0 | 6.2 | 352 | none |
| C0 | write | 500 | 500.0 | 500.0 | 100.0% | 1.8 | 1.5 | 3.1 | 5.3 | 94.2 | 21.5 | 24.8 | 20.7 | 488 | none |
| C0 | read | 10 | 10.0 | 10.0 | 100.0% | 2.8 | 2.8 | 4.4 | 4.9 | 5.6 | 5.5 | 2.4 | 1.3 | 416 | none |
| C0 | read | 100 | 100.0 | 100.0 | 100.0% | 1.3 | 1.2 | 2.2 | 4.1 | 9.9 | 8.4 | 8.8 | 3.3 | 434 | none |
| C0 | read | 500 | 500.0 | 500.0 | 100.0% | 0.8 | 0.7 | 1.3 | 3.0 | 15.0 | 15.9 | 23.8 | 7.9 | 510 | none |
| C1 | write | 10 | 10.0 | 10.0 | 100.0% | 483.3 | 514.6 | 932.1 | 939.1 | 2023.3 | 10.8 | 5.7 | 14.2 | 987 | none |
| C1 | write | 100 | 100.0 | 100.0 | 100.0% | 73.4 | 73.9 | 117.2 | 126.6 | 222.5 | 40.7 | 39.5 | 84.6 | 1271 | none |
| C1 | write | 500 | 296.1 | 248.8 | 84.0% | 5820.7 | 383.7 | 28152.3 | 30001.1 | 30004.8 | 62.0 | 75.1 | 125.2 | 3119 | dropped_iterations:12233, TIMEOUT:1913, NETWORK:928 |
| C1 | read | 10 | 10.0 | 10.0 | 100.0% | 5.2 | 4.9 | 7.3 | 8.2 | 9.6 | 8.5 | 3.4 | 7.8 | 2644 | none |
| C1 | read | 100 | 100.0 | 100.0 | 100.0% | 3.5 | 3.0 | 5.7 | 10.2 | 24.3 | 24.5 | 20.7 | 20.5 | 2439 | none |
| C1 | read | 500 | 500.0 | 500.0 | 100.0% | 5.1 | 3.5 | 14.6 | 26.9 | 59.8 | 50.3 | 76.8 | 70.7 | 2367 | none |
| C2 | write | 10 | 10.0 | 10.0 | 100.0% | 486.4 | 520.5 | 935.7 | 941.6 | 2020.5 | 10.7 | 5.7 | 14.0 | 997 | none |
| C2 | write | 100 | 100.0 | 100.0 | 100.0% | 73.9 | 74.2 | 117.6 | 126.7 | 2037.8 | 39.3 | 37.5 | 81.5 | 1279 | none |
| C2 | write | 500 | 304.6 | 261.3 | 85.7% | 5774.6 | 496.4 | 27928.9 | 30001.0 | 30009.7 | 57.3 | 68.7 | 115.3 | 3078 | dropped_iterations:11721, TIMEOUT:1818, NETWORK:787 |
| C2 | read | 10 | 10.0 | 10.0 | 100.0% | 5.1 | 4.8 | 6.9 | 7.7 | 11.3 | 7.8 | 3.5 | 6.5 | 2500 | none |
| C2 | read | 100 | 100.0 | 100.0 | 100.0% | 3.4 | 2.9 | 5.1 | 11.3 | 32.7 | 17.2 | 19.5 | 20.1 | 2376 | none |
| C2 | read | 500 | 500.0 | 500.0 | 100.0% | 5.4 | 3.4 | 13.1 | 33.8 | 202.4 | 50.2 | 75.8 | 71.7 | 2320 | none |

