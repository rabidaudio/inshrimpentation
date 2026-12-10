#/usr/bin/env sh

set -e

SCRIPT_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )
PROJECT_DIR="$SCRIPT_DIR/.."

compile=0
add=1
for item in "$@"; do
    if [[ "$item" == "overwrite" || "$item" == "update" ]]; then
        compile=1
    fi
    if [[ "$item" == "add" ]]; then
        compile=1
        add=1
    fi
done

if [[ "$compile" == "1" ]]; then
    # replace secrets and use real version
    jq -s '.[0] * .[1]' $PROJECT_DIR/config.json $PROJECT_DIR/secrets.json > $PROJECT_DIR/gokrazy/config.json
    cp $PROJECT_DIR/static-dhcp-lease.json $PROJECT_DIR/wifi.json $PROJECT_DIR/mediamtx.yml $PROJECT_DIR/go2rtc.yaml  $PROJECT_DIR/gokrazy/
    gok -i gokrazy --parent_dir $PROJECT_DIR "$@" 
    if [[ "$add" == "1" ]]; then
        # also add the dep to the template
        jq -s '.[0] * {Packages: .[1].Packages}' $PROJECT_DIR/config.json $PROJECT_DIR/gokrazy/config.json > $PROJECT_DIR/config.json.tmp
        mv $PROJECT_DIR/config.json.tmp $PROJECT_DIR/config.json
    fi
else
    # use project config
    exec gok -i "inshrimpentation" --parent_dir "$PROJECT_DIR/.." "$@"
fi
