#pragma once

#include <QString>
#include <cstdint>
#include <string>
#include <vector>

namespace MargeleT {

struct ServerProfile {
	QString id;
	QString name;
	int dcId = 2;
	std::string host;
	int port = 10443;
	QByteArray rsaPublicKeyPem;
	int64_t rsaFingerprint = 0;
	bool testMode = false;
};

// FetchServers retrieves /servers.json from MARGELET_BOOTSTRAP_URL
// (defaulting to http://127.0.0.1:8080/servers.json) with optional
// Ed25519 signature verification via MARGELET_BOOTSTRAP_PUBKEY_BASE64.
std::vector<ServerProfile> FetchServers();

// ActiveBootstrapURL returns the configured bootstrap endpoint.
QString ActiveBootstrapURL();

} // namespace MargeleT
