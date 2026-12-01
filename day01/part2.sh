#!/usr/bin/env bash

cat input|sort|uniq -c|sort -k1 -rn|awk '{print $2}'|tail -n3|paste -sd '*'|bc
