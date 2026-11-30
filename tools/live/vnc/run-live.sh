#!/bin/bash
cd /tmp
chmod +x /tmp/rfb.test
echo "=== :2 no security"
SOPPTY_VNC_ADDR=127.0.0.1:5902 SOPPTY_VNC_DISPLAY=:2 SOPPTY_VNC_XEVLOG=/tmp/soppty-vnc/xev2.log SOPPTY_VNC_RESIZE=1 /tmp/rfb.test -test.run Live -test.v -test.timeout 90s 2>&1 
echo "=== :3 VNC authentication"
SOPPTY_VNC_ADDR=127.0.0.1:5903 SOPPTY_VNC_DISPLAY=:3 SOPPTY_VNC_PASSWORD=soppty-pw /tmp/rfb.test -test.run Live -test.v -test.timeout 90s 2>&1 
