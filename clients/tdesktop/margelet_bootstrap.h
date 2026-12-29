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

struct ClientConfig {
	QString bootstrapUrl;
	QString selectedServerId;
	bool allowOfficialFallback = false;
};

ClientConfig LoadConfig();
bool SaveConfig(const ClientConfig &cfg);

// FetchAllServers queries the configured or overridden /servers.json URL
// (falling back to local margelet_servers.json) without filtering by selected id.
std::vector<ServerProfile> FetchAllServers(const QString &urlOverride = QString());

// FetchServers returns the active servers (filtered by selectedServerId if set)
// and updates CachedServers().
std::vector<ServerProfile> FetchServers();

std::vector<ServerProfile> CachedServers();
QString ActiveBootstrapURL();
QString ActiveServerLabel();

} // namespace MargeleT
