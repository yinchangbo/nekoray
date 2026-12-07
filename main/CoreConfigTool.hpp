#pragma once

#include <QCoreApplication>
#include <QProcess>
#include <QStringList>

namespace NekoGui {
    // The same installed executable provides schema and check; no other core is launched.
    inline QByteArray RunCoreConfigTool(const QStringList &args, const QByteArray &input, QString &error) {
        QString executable = QCoreApplication::applicationDirPath() + QStringLiteral("/nekobox_core");
#ifdef Q_OS_WIN
        executable += QStringLiteral(".exe");
#endif
        QProcess p;
        p.start(executable, args);
        if (!p.waitForStarted(3000)) {
            error = p.errorString();
            return {};
        }
        p.write(input);
        p.closeWriteChannel();
        if (!p.waitForFinished(7000)) {
            p.kill();
            p.waitForFinished(1000);
            error = QObject::tr("The sing-box command timed out.");
            return {};
        }
        if (p.exitStatus() != QProcess::NormalExit || p.exitCode() != 0) {
            error = QString::fromUtf8(p.readAllStandardError()).trimmed();
            if (error.isEmpty()) error = QObject::tr("The sing-box command failed.");
            return {};
        }
        return p.readAllStandardOutput();
    }
}
