# Shrimp tank monitoring

A small 2-gallon shrimp acquarium featuring a Raspberry Pi Zero 2W-based controller and web server for monitoring tank status and live streaming.

### Sensors/hardware

- Temperature ([DS18B20 1-wire](https://www.adafruit.com/product/381))
- Water level ([Milone ETape](https://milonetech.com/shop/ols/products/standard-etape))
- Web cam ([ov5647](https://www.adafruit.com/product/5390))
- Grow light (5W LED array with seprate blue channel)
- Algae detector (based on [this paper](https://sci-hub.ru/storage/2024/6595/53b8be4b5b4745dd417665d8b300610d/spilling2017.pdf#navpanes=0&view=FitH))

### Directory structure

- [`hardware/shrimp-hat`](hardware/shrimp-hat/) Raspberry Pi hat with connectors for sensors
- [`hardware/algae-detector`](hardware/algae-detector/) a custom sensor for alage levels
<!-- Live video: mediamtx or go2rtc TBD -->
- Go server for monitoring and streaming
    - [`database`](database/) sqlite for storing data and configuration
    - [`server`](server/) web server exposing video
    - [`gni`](gni/) dataset for irradiance
    - [`ads1015`](ads1015/), [`ds18b20`](ds18b20/), [`i2c`](i2c/) for hardware interfaces
- [gokrazy](https://gokrazy.org/index.html) for packaging Go programs into a Raspberry Pi appliance
- [`frontend`](frontend/) svelte web UI
- [`hardware/scenery`](hardware/scenery/) decorations inside the tank
- Also CAD components made using OnShape:
    - [Enclosure](https://cad.onshape.com/documents/8f74ccdbefb985152d23f960/w/87353d4eeef811a2b8056367/e/a5c877d87893d44313669600)
    - [Water depth/temperature jig](https://cad.onshape.com/documents/555c384b173d3ecc8dc5bb8d/w/1e74577319b254ab7db2732b/e/e3b1632c3f5ea3ac03b27d2e)
    - [Algae detector jig](https://cad.onshape.com/documents/ee3d3909877d35e60d57e924/w/06cd44b38871bc330d93a5dd/e/83ec4d3427625f7def0afdcf)
    - [scenery](https://cad.onshape.com/documents/39883a40eca863159bd2c378/w/54652084121b8f78efcd9787/e/9c7ed7719ddf95c478155d78)


### Links

- https://pinout.xyz/pinout/
- https://pip-assets.raspberrypi.com/categories/892-raspberry-pi-5/documents/RP-008370-DS-1-rp1-peripherals.pdf


### Building

```bash
# For a fresh instance
./gok.sh overwrite --full shrimp_base.img --target_storage_bytes <SD_CARD_SIZE>
# load shrimp_base.img onto the SD card, and boot up hardware
# once it's up, go to the internal server and run breakglass. Then load the config:
ssh shrimp
APP_ENV=production HOME=/perm/home/inshrimpentation /user/inshrimpentation configure /perm/home/inshrimpentation/default_config.yml

# To update a running instance:
make
```

### License

[MIT](LICENSE)

All code and design was created by a human. An LLM provided some guidance, sample code, and debugging strategies.
