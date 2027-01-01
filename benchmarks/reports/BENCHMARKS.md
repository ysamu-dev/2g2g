## 📈 Évolution des performances (v1.0.0 → v1.1.0 → v1.2.0 → v1.3.0 → v1.4.0 → v2.0.0)

| Benchmark | Temps (`v1.0.0`) | Temps (`v1.1.0`) | Temps (`v1.2.0`) | Temps (`v1.3.0`) | Temps (`v1.4.0`) | Temps (`v2.0.0`) | Gain Temps (→`v2.0.0`) | Gain Débit (→`v2.0.0`) | Gain RAM (→`v2.0.0`) | Disque (`v2.0.0`) | Profil CPU (`v2.0.0`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`Release_Matrix/ManySmallFiles/1k/1_MergeOnly_DefaultRAM`** | 60.16 ms | 61.79 ms | 66.65 ms | 65.28 ms | 66.54 ms | 62.58 ms | 🔴 +4.0% | 🔴 -3.9% | 🔴 +21.2% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1k/2_Sort_DefaultRAM`** | 61.30 ms | 62.15 ms | 66.27 ms | 68.79 ms | 66.75 ms | 63.61 ms | 🔴 +3.8% | 🔴 -3.7% | 🔴 +23.4% | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1k/3_Stream_DefaultRAM`** | — | 65.62 ms | 64.67 ms | 64.88 ms | 67.44 ms | 57.27 ms | 🟢 **-12.7%** | 🟢 **+14.5%** | 🔴 +7.4% | 0 Mo | 💾 Limité Disque (I/O) |
| **`Release_Matrix/ManySmallFiles/10k/1_MergeOnly_DefaultRAM`** | 184.18 ms | 191.89 ms | 207.53 ms | 188.95 ms | 190.12 ms | 166.60 ms | 🟢 **-9.5%** | 🟢 **+10.6%** | 🟢 **-23.5%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/10k/2_Sort_DefaultRAM`** | 218.81 ms | 218.33 ms | 195.32 ms | 199.26 ms | 196.05 ms | 153.69 ms | 🟢 **-29.8%** | 🟢 **+42.5%** | 🔴 +18.4% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/10k/3_Stream_DefaultRAM`** | — | 193.07 ms | 193.91 ms | 198.06 ms | 198.83 ms | 124.92 ms | 🟢 **-35.3%** | 🟢 **+55.7%** | 🟢 **-21.8%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/100k/1_MergeOnly_DefaultRAM`** | 595.98 ms | 621.02 ms | 597.77 ms | 587.36 ms | 587.16 ms | 413.69 ms | 🟢 **-30.6%** | 🟢 **+44.0%** | 🟢 **-85.9%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/100k/2_Sort_DefaultRAM`** | 1.07 s | 764.20 ms | 708.21 ms | 711.24 ms | 732.00 ms | 435.62 ms | 🟢 **-59.2%** | 🟢 **+145.0%** | 🟢 **-28.8%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/100k/3_Stream_DefaultRAM`** | — | 647.31 ms | 636.07 ms | 635.07 ms | 651.30 ms | 320.42 ms | 🟢 **-50.5%** | 🟢 **+101.9%** | 🟢 **-81.8%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1k/1_MergeOnly_DefaultRAM`** | 48.35 ms | 51.89 ms | 49.40 ms | 51.41 ms | 53.26 ms | 50.13 ms | 🔴 +3.7% | 🔴 -3.9% | 🔴 +11.3% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1k/2_Sort_DefaultRAM`** | 54.20 ms | 51.23 ms | 49.28 ms | 50.56 ms | 50.67 ms | 50.43 ms | 🟢 **-6.9%** | 🟢 **+7.5%** | 🔴 +10.3% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1k/3_Stream_DefaultRAM`** | — | 54.85 ms | 49.30 ms | 53.94 ms | 52.87 ms | 48.15 ms | 🟢 **-12.2%** | 🟢 **+13.8%** | 🔴 +8.9% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/1_MergeOnly_DefaultRAM`** | 99.16 ms | 78.46 ms | 80.24 ms | 80.73 ms | 88.02 ms | 60.96 ms | 🟢 **-38.5%** | 🟢 **+62.3%** | 🟢 **-29.9%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/2_Sort_DefaultRAM`** | 189.63 ms | 124.22 ms | 122.01 ms | 90.05 ms | 129.22 ms | 65.45 ms | 🟢 **-65.5%** | 🟢 **+189.3%** | 🟢 **-18.9%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/3_Stream_DefaultRAM`** | — | 154.59 ms | 114.90 ms | 83.10 ms | 119.72 ms | 64.63 ms | 🟢 **-58.2%** | 🟢 **+138.4%** | 🟢 **-23.6%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/1_MergeOnly_DefaultRAM`** | 383.08 ms | 407.25 ms | 359.68 ms | 349.47 ms | 370.79 ms | 182.79 ms | 🟢 **-52.3%** | 🟢 **+109.4%** | 🟢 **-86.8%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/2_Sort_DefaultRAM`** | 1.01 s | 698.50 ms | 628.66 ms | 475.93 ms | 717.28 ms | 265.63 ms | 🟢 **-73.8%** | 🟢 **+280.9%** | 🟢 **-47.4%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/3_Stream_DefaultRAM`** | — | 400.42 ms | 390.14 ms | 386.72 ms | 390.49 ms | 194.86 ms | 🟢 **-51.3%** | 🟢 **+104.9%** | 🟢 **-84.0%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 2.11 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.99 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_MidRAM_2GB`** | 3.74 s | 3.87 s | 3.74 s | 3.80 s | 3.92 s | 1.98 s | 🟢 **-47.1%** | 🟢 **+88.9%** | 🟢 **-98.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_FullRAM_10GB`** | 3.77 s | 3.84 s | 3.78 s | 3.88 s | 4.08 s | 2.01 s | 🟢 **-46.8%** | 🟢 **+88.0%** | 🟢 **-98.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.91 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 9.36 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 92.3 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_MidRAM_2GB`** | 8.97 s | 5.42 s | 5.46 s | 5.44 s | 6.89 s | 2.97 s | 🟢 **-66.8%** | 🟢 **+201.6%** | 🟢 **-28.5%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_FullRAM_10GB`** | 9.04 s | 5.50 s | 5.35 s | 5.44 s | 7.76 s | 3.09 s | 🟢 **-65.8%** | 🟢 **+192.1%** | 🟢 **-27.9%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.85 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.85 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_MidRAM_2GB`** | — | 4.25 s | 4.19 s | 4.22 s | 4.77 s | 1.87 s | 🟢 **-55.9%** | 🟢 **+127.0%** | 🟢 **-97.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_FullRAM_10GB`** | — | 4.27 s | 4.20 s | 4.20 s | 4.80 s | 1.86 s | 🟢 **-56.5%** | 🟢 **+129.7%** | 🟢 **-97.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.40 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.43 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_MidRAM_2GB`** | 3.23 s | 3.11 s | 3.04 s | 3.08 s | 3.20 s | 1.40 s | 🟢 **-56.8%** | 🟢 **+131.7%** | 🟢 **-98.4%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_FullRAM_10GB`** | 3.13 s | 3.12 s | 3.06 s | 3.03 s | 3.18 s | 1.41 s | 🟢 **-55.1%** | 🟢 **+122.9%** | 🟢 **-98.4%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.41 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 92.3 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.54 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 28.0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_MidRAM_2GB`** | 8.34 s | 4.71 s | 4.65 s | 4.68 s | 5.26 s | 2.47 s | 🟢 **-70.4%** | 🟢 **+237.3%** | 🟢 **-44.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_FullRAM_10GB`** | 9.76 s | 4.80 s | 4.65 s | 4.70 s | 5.47 s | 2.47 s | 🟢 **-74.7%** | 🟢 **+295.7%** | 🟢 **-44.1%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.49 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.49 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_MidRAM_2GB`** | — | 3.47 s | 3.41 s | 3.43 s | 3.62 s | 1.50 s | 🟢 **-56.9%** | 🟢 **+132.1%** | 🟢 **-98.0%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_FullRAM_10GB`** | — | 3.47 s | 3.42 s | 3.41 s | 3.64 s | 1.48 s | 🟢 **-57.5%** | 🟢 **+135.1%** | 🟢 **-98.0%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.54 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.52 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.51 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_FullRAM_10GB`** | 12.47 s | 12.63 s | 12.30 s | 12.20 s | 12.50 s | 5.49 s | 🟢 **-56.0%** | 🟢 **+127.4%** | 🟢 **-99.6%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 24.61 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 375.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 25.78 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 375.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 27.06 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 375.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_FullRAM_10GB`** | 33.14 s | 19.41 s | 18.96 s | 19.19 s | 19.37 s | 10.12 s | 🟢 **-69.5%** | 🟢 **+227.5%** | 🟢 **-44.9%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.78 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.80 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.85 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_FullRAM_10GB`** | — | 14.03 s | 13.57 s | 13.58 s | 13.75 s | 5.82 s | 🟢 **-58.5%** | 🟢 **+141.1%** | 🟢 **-99.5%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Engine_ManySmallFiles`** | — | — | — | — | — | 1.01 s | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_FewLargeFiles/InMemory_256MB`** | — | — | — | — | — | 133.62 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_FewLargeFiles/SpillToDisk_15MB`** | — | — | — | — | — | 334.66 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_MassiveFiles`** | — | — | — | — | — | 16.45 s | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/1000`** | — | — | — | — | — | 1.85 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/1000`** | — | — | — | — | — | 1.17 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/10000`** | — | — | — | — | — | 15.25 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/10000`** | — | — | — | — | — | 7.89 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/50000`** | — | — | — | — | — | 59.08 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/50000`** | — | — | — | — | — | 34.93 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/1000`** | — | — | — | — | — | 245 ns | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/1000`** | — | — | — | — | — | 1.52 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/10000`** | — | — | — | — | — | 2.44 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/10000`** | — | — | — | — | — | 13.73 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/50000`** | — | — | — | — | — | 12.11 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/50000`** | — | — | — | — | — | 67.28 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_All/TempFileStore/1000`** | — | — | — | — | — | 1.66 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_All/TempFileStore/10000`** | — | — | — | — | — | 14.15 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`HybridStore_Spillover/Items_5000`** | — | — | — | — | — | 4.88 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`HybridStore_Spillover/Items_25000`** | — | — | — | — | — | 19.97 ms | *N/A* | *N/A* | *N/A* | — | — |
