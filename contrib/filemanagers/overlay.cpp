#include "helper.h"
#include <KOverlayIconPlugin>
#include <QCache>
#include <QDateTime>
#include <QSet>
#include <QTimer>

class GroveOverlay : public KOverlayIconPlugin
{
    Q_OBJECT
    Q_PLUGIN_METADATA(IID "org.kde.overlayicon.grove")
    struct Entry {
        QStringList icons;
        qint64 expires;
    };
    QCache<QString, Entry> cache{4096};
    QSet<QString> pending;
    bool busy = false;

    void flush()
    {
        QJsonArray batch;
        while (!pending.empty() && batch.size() < 512) {
            batch.append(*pending.begin());
            pending.erase(pending.begin());
        }
        auto *process = new QProcess(this);
        auto finish = [this, process, batch]() {
            auto result = QJsonDocument::fromJson(process->readAllStandardOutput()).object();
            process->deleteLater();
            for (const auto &value : batch) {
                const auto path = value.toString();
                const auto icon = result.value(path).toObject().value("icon").toString();
                const QStringList icons = icon.isEmpty() ? QStringList{} : QStringList{icon};
                cache.insert(path, new Entry{icons, QDateTime::currentMSecsSinceEpoch() + 10000});
                if (!icons.isEmpty())
                    Q_EMIT overlaysChanged(QUrl::fromLocalFile(path), icons);
            }
            busy = !pending.empty();
            if (busy)
                QTimer::singleShot(0, this, &GroveOverlay::flush);
        };
        connect(process, qOverload<int, QProcess::ExitStatus>(&QProcess::finished), this, finish);
        connect(process, &QProcess::errorOccurred, this, [finish](QProcess::ProcessError error) {
            if (error == QProcess::FailedToStart)
                finish();
        });
        QTimer::singleShot(10000, process, &QProcess::kill);
        startHelper(process, {{"paths", batch}});
    }

public:
    QStringList getOverlays(const QUrl &url) override
    {
        const auto path = localPath(url);
        if (path.isEmpty())
            return {};
        const auto *entry = cache.object(path);
        if (entry && entry->expires > QDateTime::currentMSecsSinceEpoch())
            return entry->icons;
        pending.insert(path);
        if (!busy) {
            busy = true;
            QTimer::singleShot(30, this, &GroveOverlay::flush);
        }
        return {};
    }
};
#include "overlay.moc"
