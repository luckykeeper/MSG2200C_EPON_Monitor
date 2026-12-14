#!/bin/sh
# 将本段追加到光猫的 /usr/app/conf/start_java.sh 末尾。
# 如果二进制安装路径不同，请同步修改下面的路径。
if ! ps | grep -q "[p]on_monitor"; then
  /usr/app/pon_monitor/pon_monitor >/dev/null 2>&1 &
fi
