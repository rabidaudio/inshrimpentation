import themeOpts from 'geo-bootstrap/swatch/variables.less?raw'


const escapeRegex = (str) => str.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")

function getThemeValue(name) {
    const match = Array.from(themeOpts.matchAll(new RegExp(`^.*${escapeRegex(name)}:(.*);.*$`, "gm")))
    if (match.length === 0) {
        return null
    }
    return match[0][1].trim()
}

export const Colors = Object.fromEntries([
    '@blue',
    '@blueDark',
    '@green',
    '@red',
    '@yellow',
    '@orange',
    '@pink',
    '@purple',
].map(n => [n, getThemeValue(n)]))

export const SansFontFamily = getThemeValue('@sansFontFamily')
export const SerifFontFamily = getThemeValue('@serifFontFamily')

let i = 0
export function getNextThemeColor() {
    const colors = Object.values(Colors)
    return colors[i++ % colors.length]
}