#pragma once
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QProcess>
#include <QUrl>

inline QString localPath(const QUrl &url)
{
    if (!url.isLocalFile() || !url.host().isEmpty() || url.hasQuery() || url.hasFragment())
        return {};
    return url.toLocalFile();
}

inline void startHelper(QProcess *process, const QJsonObject &request)
{
    process->start(QStringLiteral("/usr/lib/grove/grove-files"), QStringList{});
    process->write(QJsonDocument(request).toJson(QJsonDocument::Compact));
    process->closeWriteChannel();
}
