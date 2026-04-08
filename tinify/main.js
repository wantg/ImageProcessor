const fs = require('node:fs');
const path = require('node:path');
const tinify = require("tinify");
tinify.key = "2slcFlQT0mr4FQtZdHL2g0kRqGnp68L7";

function walkSync(dir) {
    const _files = [];
    const files = fs.readdirSync(dir);
    files.forEach((file) => {
        const filePath = path.join(dir, file);
        const stats = fs.statSync(filePath);
        if (stats.isDirectory()) {
            _files.push(...walkSync(filePath));
        } else {
            _files.push(path.resolve(filePath));
        }
    });
    return _files;
}

const main = async () => {
    var idx = 0;
    for (const filePath of walkSync('../original')) {
        idx++;
        console.log(`[${idx}] ${filePath}`);
        const source = tinify.fromFile(filePath);
        const targeFilePath = filePath.replace('original', 'optimized');
        if (!fs.existsSync(path.dirname(targeFilePath))) {
            fs.mkdirSync(path.dirname(targeFilePath), { recursive: true });
        }
        if (idx % 5 === 0) {
            await source.toFile(targeFilePath);
        } else {
            source.toFile(targeFilePath);
        }
    }
}

main()