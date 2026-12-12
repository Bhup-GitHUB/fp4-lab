# fp4-lab

When rows have very different magnitudes, a single scale rounds most small weights to zero.
On the mixed sample below, NVFP4 gives each group of 16 weights its own scale and cuts mean squared error by a factor of 6.2.

This is the format in software on synthetic weights. It measures rounding error, not model quality or GPU speed.

Build with `go build .` using Go 1.22.2 or later. Both runs use `--n 1048576 --seed 1` (the defaults).

```
$ ./fp4-lab compare --dist mixed
format       bits/w         mse  snr(dB)     max abs   zeroed   matvec
single        4.000  9.6009e-04    12.52  3.2394e-01   82.00%   22.46%
mxfp4         4.250  2.3154e-04    18.70  2.4999e-01   11.06%   11.46%
nvfp4         4.500  1.5460e-04    20.45  2.5692e-01    6.74%    9.08%
fp8           8.000  1.2024e-05    31.54  7.1696e-02    0.10%    2.54%
```

Mixed rows have 256 weights each, with standard deviations sampled log-uniformly from 0.0005 to 0.5.
Try `--dist normal` for a fixed 0.02 standard deviation or `--dist outliers` to multiply 1% of those weights by 50.
`zeroed` counts the share of nonzero weights lost. `matvec` is the relative L2 error on one shared random input vector.

```
$ ./fp4-lab sweep-block --dist mixed
block        bits/w         mse  snr(dB)     max abs   zeroed   matvec
4             6.000  8.7753e-05    22.91  2.5692e-01    4.37%    7.16%
8             5.000  1.2475e-04    21.38  2.5692e-01    5.67%    8.32%
16            4.500  1.5460e-04    20.45  2.5692e-01    6.74%    9.08%
32            4.250  1.7757e-04    19.85  2.7861e-01    7.68%    9.57%
64            4.125  1.9227e-04    19.50  2.7861e-01    8.51%    9.70%
128           4.063  2.0298e-04    19.27  2.7861e-01    9.28%   10.17%
whole         4.000  9.6009e-04    12.52  3.2394e-01   82.00%   22.46%
```

The sweep writes `block.csv` and uses E4M3 block scales by default. `whole` always uses one float32 scale.
Try `compare --block 8 --scale pow2` to add a custom row. Scale choices are `e4m3`, `pow2` and `float32`.
`show --value 0.0137` replaces the first sample before computing scales. `size --params 671e9` counts packed bytes including scales.

## Sources

NVIDIA describes the format in [Introducing NVFP4 for Efficient and Accurate Low-Precision Inference](https://developer.nvidia.com/blog/introducing-nvfp4-for-efficient-and-accurate-low-precision-inference/).
Fireworks AI reports over 250 tokens/s on DeepSeek V3 with B200 GPUs in [FireAttention V4](https://fireworks.ai/blog/fireattention-v4-fp4-inference-b200).
