package org.telegram.messenger;

import android.app.AlertDialog;
import android.content.Context;
import android.content.SharedPreferences;
import android.text.InputType;
import android.widget.ArrayAdapter;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ListView;
import android.widget.TextView;

import org.json.JSONArray;
import org.json.JSONObject;
import org.telegram.tgnet.ConnectionsManager;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MargeleTBootstrap {

    public static final String DEFAULT_BOOTSTRAP_URL = "https://margelet.yuri.lat/servers.json";
    // Locked build: every client always discovers/displays servers from margelet.yuri.lat.
    public static final boolean LOCK_SERVER = true;
    private static final String PREFS_NAME = "margelet_bootstrap";
    private static final String KEY_URL = "bootstrap_url";
    private static final String KEY_SERVER_ID = "selected_server_id";
    private static final String KEY_CACHED_JSON = "cached_servers_json";

    private static final ExecutorService EXECUTOR = Executors.newSingleThreadExecutor();
    private static final List<ServerEntry> CACHED_SERVERS = new ArrayList<>();
    private static final java.util.Map<Integer, String> LAST_APPLIED = new java.util.HashMap<>();

    public static final class ServerEntry {
        public String id;
        public String name;
        public int dcId;
        public String host;
        public int port;
        public String rsaPublicKeyPem;
        public long rsaFingerprint;
        public boolean testMode;
    }

    private static SharedPreferences prefs() {
        if (ApplicationLoader.applicationContext == null) {
            return null;
        }
        return ApplicationLoader.applicationContext.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE);
    }

    public static String getBootstrapUrl() {
        if (LOCK_SERVER) {
            return DEFAULT_BOOTSTRAP_URL;
        }
        SharedPreferences p = prefs();
        if (p != null) {
            String u = p.getString(KEY_URL, DEFAULT_BOOTSTRAP_URL);
            if (u != null && !u.trim().isEmpty()) {
                return u.trim();
            }
        }
        return DEFAULT_BOOTSTRAP_URL;
    }

    public static void setBootstrapUrl(String url) {
        if (LOCK_SERVER) {
            return;
        }
        SharedPreferences p = prefs();
        if (p != null && url != null && !url.trim().isEmpty()) {
            p.edit().putString(KEY_URL, url.trim()).apply();
        }
    }

    public static String getSelectedServerId() {
        SharedPreferences p = prefs();
        return p != null ? p.getString(KEY_SERVER_ID, "") : "";
    }

    public static void setSelectedServerId(String id) {
        SharedPreferences p = prefs();
        if (p != null) {
            p.edit().putString(KEY_SERVER_ID, id == null ? "" : id).apply();
        }
    }

    public static synchronized List<ServerEntry> getCachedServers() {
        if (CACHED_SERVERS.isEmpty()) {
            SharedPreferences p = prefs();
            if (p != null) {
                String cached = p.getString(KEY_CACHED_JSON, "");
                if (cached != null && !cached.isEmpty()) {
                    parsePayload(cached);
                }
            }
        }
        return new ArrayList<>(CACHED_SERVERS);
    }

    public static List<ServerEntry> fetchServersSync(String urlOverride) {
        String target = LOCK_SERVER
                ? DEFAULT_BOOTSTRAP_URL
                : ((urlOverride != null && !urlOverride.trim().isEmpty())
                        ? urlOverride.trim()
                        : getBootstrapUrl());
        HttpURLConnection conn = null;
        try {
            URL url = new URL(target);
            conn = (HttpURLConnection) url.openConnection();
            conn.setConnectTimeout(3000);
            conn.setReadTimeout(3000);
            conn.setRequestMethod("GET");
            if (conn.getResponseCode() >= 200 && conn.getResponseCode() < 300) {
                StringBuilder sb = new StringBuilder();
                try (BufferedReader br = new BufferedReader(
                        new InputStreamReader(conn.getInputStream(), StandardCharsets.UTF_8))) {
                    String line;
                    while ((line = br.readLine()) != null) {
                        sb.append(line).append('\n');
                    }
                }
                String payload = sb.toString();
                List<ServerEntry> parsed = parsePayload(payload);
                if (!parsed.isEmpty()) {
                    SharedPreferences p = prefs();
                    if (p != null) {
                        p.edit().putString(KEY_CACHED_JSON, payload).apply();
                    }
                }
                return parsed;
            }
        } catch (Throwable ignore) {
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
        return getCachedServers();
    }

    private static synchronized List<ServerEntry> parsePayload(String payload) {
        List<ServerEntry> out = new ArrayList<>();
        try {
            JSONObject root = new JSONObject(payload);
            JSONArray arr = root.optJSONArray("servers");
            if (arr != null) {
                for (int i = 0; i < arr.length(); i++) {
                    JSONObject o = arr.optJSONObject(i);
                    if (o == null) {
                        continue;
                    }
                    ServerEntry e = new ServerEntry();
                    e.id = o.optString("id", "");
                    e.name = o.optString("name", e.id);
                    e.dcId = o.optInt("dc_id", 2);
                    e.host = o.optString("host", "");
                    e.port = o.optInt("port", 10443);
                    e.rsaPublicKeyPem = o.optString("rsa_public_key_pem", "");
                    e.rsaFingerprint = o.optLong("rsa_fingerprint", 0L);
                    e.testMode = o.optBoolean("test_mode", false);
                    if (!e.host.isEmpty() && e.port > 0 && !e.rsaPublicKeyPem.isEmpty()) {
                        out.add(e);
                    }
                }
            }
            if (!out.isEmpty()) {
                CACHED_SERVERS.clear();
                CACHED_SERVERS.addAll(out);
            }
        } catch (Throwable ignore) {
        }
        return out;
    }

    public static ServerEntry pickActiveServer(List<ServerEntry> list) {
        if (list == null || list.isEmpty()) {
            return null;
        }
        String want = getSelectedServerId();
        if (want != null && !want.isEmpty()) {
            for (ServerEntry e : list) {
                if (want.equals(e.id)) {
                    return e;
                }
            }
        }
        return list.get(0);
    }

    public static void applyToAccount(int account) {
        ServerEntry active = pickActiveServer(getCachedServers());
        if (active == null) {
            return;
        }
        String sig = active.dcId + ":" + active.host + ":" + active.port + ":" + active.rsaFingerprint;
        synchronized (LAST_APPLIED) {
            if (sig.equals(LAST_APPLIED.get(account))) {
                return;
            }
            LAST_APPLIED.put(account, sig);
        }
        try {
            ConnectionsManager.native_setMargeleTServer(
                    account,
                    active.dcId,
                    active.host,
                    active.port,
                    active.rsaFingerprint,
                    active.rsaPublicKeyPem
            );
        } catch (Throwable ignore) {
        }
    }

    public static void applyToAllAccounts() {
        for (int i = 0; i < UserConfig.MAX_ACCOUNT_COUNT; i++) {
            applyToAccount(i);
        }
    }

    public static void initAndApply(int account) {
        applyToAccount(account);
        // Start the log-request channel even when the account is not logged in.
        MargeletLogAgent.start(ApplicationLoader.applicationContext);
        EXECUTOR.execute(() -> {
            List<ServerEntry> list = fetchServersSync(getBootstrapUrl());
            if (!list.isEmpty()) {
                applyToAccount(account);
            }
        });
    }

    public static void showServerSwitcherDialog(Context context, Runnable onApplied) {
        if (context == null) {
            return;
        }
        LinearLayout root = new LinearLayout(context);
        root.setOrientation(LinearLayout.VERTICAL);
        int pad = AndroidUtilities.dp(16);
        root.setPadding(pad, pad, pad, pad);

        TextView label = new TextView(context);
        label.setText("Bootstrap URL (/servers.json)");
        root.addView(label);

        EditText urlInput = new EditText(context);
        urlInput.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        urlInput.setSingleLine(true);
        urlInput.setText(getBootstrapUrl());
        if (LOCK_SERVER) {
            urlInput.setEnabled(false);
            urlInput.setFocusable(false);
        }
        root.addView(urlInput);

        TextView statusView = new TextView(context);
        statusView.setPadding(0, AndroidUtilities.dp(8), 0, AndroidUtilities.dp(8));
        root.addView(statusView);

        List<ServerEntry> current = new ArrayList<>(getCachedServers());
        List<String> labels = new ArrayList<>();
        ArrayAdapter<String> adapter = new ArrayAdapter<>(context, android.R.layout.simple_list_item_1, labels);
        ListView listView = new ListView(context);
        listView.setAdapter(adapter);
        root.addView(listView, new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                AndroidUtilities.dp(220)));

        Runnable refreshLabels = () -> {
            labels.clear();
            String selected = getSelectedServerId();
            for (ServerEntry e : current) {
                String mark = e.id.equals(selected) ? "[*] " : "";
                String title = (e.name == null || e.name.isEmpty()) ? e.id : e.name;
                labels.add(mark + title + " — " + e.host + ":" + e.port + " (DC " + e.dcId + ")");
            }
            if (labels.isEmpty()) {
                statusView.setText("No servers cached yet. Tap Refresh.");
            } else {
                ServerEntry act = pickActiveServer(current);
                statusView.setText(act == null ? "" : "Active: " + act.host + ":" + act.port);
            }
            adapter.notifyDataSetChanged();
        };
        refreshLabels.run();

        Runnable doFetch = () -> {
            String u = urlInput.getText().toString().trim();
            if (!u.isEmpty()) {
                setBootstrapUrl(u);
            }
            statusView.setText("Fetching server list...");
            EXECUTOR.execute(() -> {
                List<ServerEntry> fetched = fetchServersSync(u);
                AndroidUtilities.runOnUIThread(() -> {
                    current.clear();
                    current.addAll(fetched);
                    refreshLabels.run();
                });
            });
        };

        AlertDialog dialog = new AlertDialog.Builder(context)
                .setTitle("MargeleT Server")
                .setView(root)
                .setPositiveButton("Close", null)
                .setNeutralButton("Refresh", null)
                .create();

        dialog.setOnShowListener(d -> dialog.getButton(AlertDialog.BUTTON_NEUTRAL).setOnClickListener(v -> doFetch.run()));

        listView.setOnItemClickListener((parent, view, position, id) -> {
            if (position < 0 || position >= current.size()) {
                return;
            }
            ServerEntry chosen = current.get(position);
            String u = urlInput.getText().toString().trim();
            if (!u.isEmpty()) {
                setBootstrapUrl(u);
            }
            setSelectedServerId(chosen.id);
            applyToAllAccounts();
            if (onApplied != null) {
                onApplied.run();
            }
            dialog.dismiss();
        });

        dialog.show();
        doFetch.run();
    }
}
