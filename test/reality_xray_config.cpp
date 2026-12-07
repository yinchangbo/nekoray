#include "fmt/XrayRealityConfig.hpp"

#include <QJsonDocument>
#include <iostream>

using namespace NekoGui_fmt;

int main(int argc, char **argv) {
    if (!RealityMLKEMFlag("true") || !RealityMLKEMFlag(" 1 ") ||
        RealityMLKEMFlag("false") || RealityMLKEMFlag({})) return 1;
    if (argc != 5) return 2;
    const auto config = BuildXrayRealityConfig(QByteArray(argv[1]).toInt(), QByteArray(argv[2]).toInt(),
                                               "8ed472da-45a5-4af9-826a-35a235c6061c",
                                               "xtls-rprx-vision", "cover.test",
                                               QString::fromLatin1(argv[3]), QString::fromLatin1(argv[4]), {});
    std::cout << QJsonDocument(config).toJson(QJsonDocument::Compact).constData();
}
