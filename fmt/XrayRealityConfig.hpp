#pragma once

#include <QJsonArray>
#include <QJsonObject>
#include <QString>

namespace NekoGui_fmt {
    inline bool RealityMLKEMFlag(const QString &value) {
        const auto flag = value.trimmed().toLower();
        return flag == "true" || flag == "1";
    }

    // sing-box's existing direct inbound forwards mappingPort to the actual node.
    // Keep the REALITY serverName independent of that loopback TCP address.
    inline QJsonObject BuildXrayRealityConfig(int mappingPort, int socksPort, const QString &uuid,
                                              const QString &flow, const QString &serverName,
                                              const QString &publicKey, const QString &shortId,
                                              const QString &spiderX) {
        QJsonObject user{{"id", uuid}, {"encryption", "none"}};
        if (!flow.isEmpty()) user["flow"] = flow;

        QJsonObject reality{{"fingerprint", "chrome"}, {"serverName", serverName},
                            {"password", publicKey}, {"shortId", shortId}};
        if (!spiderX.isEmpty()) reality["spiderX"] = spiderX;

        return {
            {"log", QJsonObject{{"loglevel", "warning"}}},
            {"inbounds", QJsonArray{QJsonObject{
                {"listen", "127.0.0.1"}, {"port", socksPort}, {"protocol", "socks"},
                {"settings", QJsonObject{{"auth", "noauth"}, {"udp", true}}},
            }}},
            {"outbounds", QJsonArray{QJsonObject{
                {"protocol", "vless"},
                {"settings", QJsonObject{{"vnext", QJsonArray{QJsonObject{
                    {"address", "127.0.0.1"}, {"port", mappingPort}, {"users", QJsonArray{user}},
                }}}}},
                {"streamSettings", QJsonObject{
                    {"network", "raw"}, {"security", "reality"}, {"realitySettings", reality},
                }},
            }}},
        };
    }
}
