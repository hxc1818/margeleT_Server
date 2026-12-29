#include "mtproto/margelet_bootstrap.h"

#include <QtCore/QByteArray>
#include <QtCore/QCoreApplication>
#include <QtCore/QEventLoop>
#include <QtCore/QFile>
#include <QtCore/QJsonArray>
#include <QtCore/QJsonDocument>
#include <QtCore/QJsonObject>
#include <QtCore/QProcessEnvironment>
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
		pub.size());
	if (!pkey) {
		return false;
	}
	EVP_MD_CTX *ctx = EVP_MD_CTX_new();
	bool ok = false;
	if (ctx && EVP_DigestVerifyInit(ctx, nullptr, nullptr, nullptr, pkey) == 1) {
		ok = EVP_DigestVerify(
			ctx,
			reinterpret_cast<const unsigned char *>(sig.constData()),
			sig.size(),
			reinterpret_cast<const unsigned char *>(payload.constData()),
			payload.size()) == 1;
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
	const auto wantId = qEnvironmentVariable("MARGELET_SERVER_ID");
	for (const auto &v : arr) {
		const auto o = v.toObject();
		ServerProfile p;
		p.id = o.value(QStringLiteral("id")).toString();
		if (!wantId.isEmpty() && p.id != wantId) {
			continue;
		}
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

QString ActiveBootstrapURL() {
	const auto envUrl = qEnvironmentVariable("MARGELET_BOOTSTRAP_URL");
	if (!envUrl.isEmpty()) {
		return envUrl;
	}
	return QStringLiteral("http://127.0.0.1:8080/servers.json");
}

std::vector<ServerProfile> FetchServers() {
	const auto urlStr = ActiveBootstrapURL();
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
		QFile fallback(QStringLiteral("margelet_servers.json"));
		if (fallback.open(QIODevice::ReadOnly)) {
			payload = fallback.readAll();
		}
	}
	return ParseServersPayload(payload);
}

} // namespace MargeleT
