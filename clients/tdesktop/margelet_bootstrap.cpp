#include "mtproto/margelet_bootstrap.h"

#include <QtCore/QByteArray>
#include <QtCore/QCoreApplication>
#include <QtCore/QDir>
#include <QtCore/QEventLoop>
#include <QtCore/QFile>
#include <QtCore/QJsonArray>
#include <QtCore/QJsonDocument>
#include <QtCore/QJsonObject>
#include <QtCore/QMutex>
#include <QtCore/QMutexLocker>
#include <QtCore/QTimer>
#include <QtCore/QUrl>
#include <QtNetwork/QNetworkAccessManager>
#include <QtNetwork/QNetworkReply>
#include <QtNetwork/QNetworkRequest>

extern "C" {
#include <openssl/evp.h>
}

namespace MargeleT {
namespace {

QString DefaultBootstrapUrl() {
	return QStringLiteral("http://127.0.0.1:8080/servers.json");
}

QMutex &StateMutex() {
	static QMutex m;
	return m;
}

std::vector<ServerProfile> &CachedList() {
	static std::vector<ServerProfile> list;
	return list;
}

QString ConfigFilePath() {
	if (QCoreApplication::instance()) {
		return QDir(QCoreApplication::applicationDirPath())
			.filePath(QStringLiteral("margelet_config.json"));
	}
	return QStringLiteral("margelet_config.json");
}

QString ServersFallbackPath() {
	if (QCoreApplication::instance()) {
		const auto next = QDir(QCoreApplication::applicationDirPath())
			.filePath(QStringLiteral("margelet_servers.json"));
		if (QFile::exists(next)) {
			return next;
		}
	}
	return QStringLiteral("margelet_servers.json");
}

bool VerifyEd25519Signature(
		const QByteArray &payload,
		const QByteArray &sigB64,
		const QByteArray &pubB64) {
	if (pubB64.isEmpty()) {
		return true;
	}
	const auto sig = QByteArray::fromBase64(sigB64);
	const auto pub = QByteArray::fromBase64(pubB64);
	if (sig.size() != 64 || pub.size() != 32) {
		return false;
	}
	EVP_PKEY *pkey = EVP_PKEY_new_raw_public_key(
		EVP_PKEY_ED25519,
		nullptr,
		reinterpret_cast<const unsigned char *>(pub.constData()),
		static_cast<size_t>(pub.size()));
	if (!pkey) {
		return false;
	}
	EVP_MD_CTX *ctx = EVP_MD_CTX_new();
	bool ok = false;
	if (ctx && EVP_DigestVerifyInit(ctx, nullptr, nullptr, nullptr, pkey) == 1) {
		ok = EVP_DigestVerify(
			ctx,
			reinterpret_cast<const unsigned char *>(sig.constData()),
			static_cast<size_t>(sig.size()),
			reinterpret_cast<const unsigned char *>(payload.constData()),
			static_cast<size_t>(payload.size())) == 1;
	}
	if (ctx) {
		EVP_MD_CTX_free(ctx);
	}
	EVP_PKEY_free(pkey);
	return ok;
}

std::vector<ServerProfile> ParseServersPayload(const QByteArray &jsonBytes) {
	std::vector<ServerProfile> out;
	QJsonParseError err{};
	const auto doc = QJsonDocument::fromJson(jsonBytes, &err);
	if (err.error != QJsonParseError::NoError || !doc.isObject()) {
		return out;
	}
	const auto arr = doc.object().value(QStringLiteral("servers")).toArray();
	for (const auto &v : arr) {
		const auto o = v.toObject();
		ServerProfile p;
		p.id = o.value(QStringLiteral("id")).toString();
		p.name = o.value(QStringLiteral("name")).toString();
		p.dcId = o.value(QStringLiteral("dc_id")).toInt(2);
		p.host = o.value(QStringLiteral("host")).toString().toStdString();
		p.port = o.value(QStringLiteral("port")).toInt(10443);
		p.rsaPublicKeyPem = o.value(QStringLiteral("rsa_public_key_pem")).toString().toUtf8();
		p.rsaFingerprint = static_cast<int64_t>(
			o.value(QStringLiteral("rsa_fingerprint")).toVariant().toLongLong());
		p.testMode = o.value(QStringLiteral("test_mode")).toBool(false);
		if (!p.host.empty() && p.port > 0 && !p.rsaPublicKeyPem.isEmpty()) {
			out.push_back(std::move(p));
		}
	}
	return out;
}

} // namespace

ClientConfig LoadConfig() {
	ClientConfig cfg;
	cfg.bootstrapUrl = DefaultBootstrapUrl();

	QFile f(ConfigFilePath());
	if (f.open(QIODevice::ReadOnly)) {
		const auto doc = QJsonDocument::fromJson(f.readAll());
		if (doc.isObject()) {
			const auto obj = doc.object();
			const auto u = obj.value(QStringLiteral("bootstrap_url")).toString().trimmed();
			if (!u.isEmpty()) {
				cfg.bootstrapUrl = u;
			}
			cfg.selectedServerId = obj.value(QStringLiteral("selected_server_id")).toString().trimmed();
			cfg.allowOfficialFallback = obj.value(QStringLiteral("allow_official_fallback")).toBool(false);
		}
	}

	const auto envUrl = qEnvironmentVariable("MARGELET_BOOTSTRAP_URL").trimmed();
	if (!envUrl.isEmpty()) {
		cfg.bootstrapUrl = envUrl;
	}
	const auto envId = qEnvironmentVariable("MARGELET_SERVER_ID").trimmed();
	if (!envId.isEmpty()) {
		cfg.selectedServerId = envId;
	}
	if (!qEnvironmentVariableIsEmpty("MARGELET_ALLOW_OFFICIAL_FALLBACK")) {
		cfg.allowOfficialFallback = true;
	}
	return cfg;
}

bool SaveConfig(const ClientConfig &cfg) {
	QJsonObject obj;
	obj.insert(QStringLiteral("bootstrap_url"), cfg.bootstrapUrl.isEmpty() ? DefaultBootstrapUrl() : cfg.bootstrapUrl);
	obj.insert(QStringLiteral("selected_server_id"), cfg.selectedServerId);
	obj.insert(QStringLiteral("allow_official_fallback"), cfg.allowOfficialFallback);
	QFile f(ConfigFilePath());
	if (!f.open(QIODevice::WriteOnly | QIODevice::Truncate)) {
		return false;
	}
	f.write(QJsonDocument(obj).toJson(QJsonDocument::Indented));
	return true;
}

QString ActiveBootstrapURL() {
	return LoadConfig().bootstrapUrl;
}

std::vector<ServerProfile> FetchAllServers(const QString &urlOverride) {
	const auto urlStr = urlOverride.trimmed().isEmpty()
		? ActiveBootstrapURL()
		: urlOverride.trimmed();

	QNetworkAccessManager nam;
	QNetworkRequest req{ QUrl(urlStr) };
	req.setTransferTimeout(3000);

	QEventLoop loop;
	QTimer timer;
	timer.setSingleShot(true);
	QObject::connect(&timer, &QTimer::timeout, &loop, &QEventLoop::quit);

	QNetworkReply *reply = nam.get(req);
	QObject::connect(reply, &QNetworkReply::finished, &loop, &QEventLoop::quit);
	timer.start(3500);
	loop.exec();

	QByteArray payload;
	if (reply->isFinished() && reply->error() == QNetworkReply::NoError) {
		const auto sigHdr = reply->rawHeader("X-MargeleT-Signature");
		const auto raw = reply->readAll();
		const auto pubEnv = qEnvironmentVariable("MARGELET_BOOTSTRAP_PUBKEY_BASE64").toUtf8();
		if (VerifyEd25519Signature(raw, sigHdr, pubEnv)) {
			payload = raw;
		}
	}
	reply->deleteLater();

	if (payload.isEmpty()) {
		QFile fallback(ServersFallbackPath());
		if (fallback.open(QIODevice::ReadOnly)) {
			payload = fallback.readAll();
		}
	}

	auto all = ParseServersPayload(payload);
	{
		QMutexLocker lock(&StateMutex());
		CachedList() = all;
	}
	return all;
}

std::vector<ServerProfile> FetchServers() {
	const auto cfg = LoadConfig();
	const auto all = FetchAllServers(cfg.bootstrapUrl);
	if (cfg.selectedServerId.isEmpty()) {
		return all;
	}
	std::vector<ServerProfile> filtered;
	for (const auto &s : all) {
		if (s.id == cfg.selectedServerId) {
			filtered.push_back(s);
		}
	}
	return filtered.empty() ? all : filtered;
}

std::vector<ServerProfile> CachedServers() {
	QMutexLocker lock(&StateMutex());
	return CachedList();
}

QString ActiveServerLabel() {
	const auto cfg = LoadConfig();
	const auto cached = CachedServers();
	if (!cfg.selectedServerId.isEmpty()) {
		for (const auto &s : cached) {
			if (s.id == cfg.selectedServerId) {
				const auto title = s.name.isEmpty() ? s.id : s.name;
				return title + QStringLiteral(" (") + QString::fromStdString(s.host) + QStringLiteral(":") + QString::number(s.port) + QStringLiteral(")");
			}
		}
		return cfg.selectedServerId;
	}
	if (!cached.empty()) {
		const auto &s = cached.front();
		const auto title = s.name.isEmpty() ? s.id : s.name;
		return title + QStringLiteral(" (") + QString::fromStdString(s.host) + QStringLiteral(":") + QString::number(s.port) + QStringLiteral(")");
	}
	return cfg.bootstrapUrl;
}

} // namespace MargeleT
