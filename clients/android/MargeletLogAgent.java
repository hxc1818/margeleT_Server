package org.telegram.messenger;

import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageInfo;
import android.os.Build;
import android.text.TextUtils;

import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileInputStream;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.ArrayDeque;
import java.util.Date;
import java.util.Locale;
import java.util.UUID;

// MargeletLogAgent keeps a long-poll channel to the Margelet server even before login.
// When the server requests diagnostics, the device shows an Allow/Deny dialog.
public class MargeletLogAgent {

    private static final String PREFS = "margelet_log_agent";
    private static final String KEY_DEVICE_ID = "device_id";

    private static final Object PROMPT_LOCK = new Object();
    private static final ArrayDeque<String[]> PROMPT_QUEUE = new ArrayDeque<>();
    private static boolean promptRunning = false;

    private static volatile boolean started = false;
    private static volatile Context appContext = null;

    public static void start(Context context) {
        if (context == null) {
            return;
        }
        final Context app = context.getApplicationContext() != null ? context.getApplicationContext() : context;
        appContext = app;
        if (started) {
            return;
        }
        synchronized (MargeletLogAgent.class) {
            if (started) {
                return;
            }
            started = true;
        }
        Thread t = new Thread(new Runnable() {
            @Override
            public void run() {
                pollLoop(app);
            }
        }, "MargeletLogAgent");
        t.setDaemon(true);
        t.start();
    }

    public static String getDeviceId(Context context) {
        if (context == null) {
            context = appContext;
        }
        if (context == null) {
            return "unknown-device";
        }
        SharedPreferences p = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
        String id = p.getString(KEY_DEVICE_ID, "");
        if (TextUtils.isEmpty(id)) {
            id = UUID.randomUUID().toString();
            p.edit().putString(KEY_DEVICE_ID, id).apply();
        }
        return id;
    }

    private static String endpointBase() {
        try {
            URL u = new URL(MargeleTBootstrap.getBootstrapUrl());
            String path = u.getPath();
            if (path == null) {
                path = "";
            }
            int idx = path.lastIndexOf('/');
            String basePath = idx >= 0 ? path.substring(0, idx) : "";
            String port = u.getPort() > 0 ? ":" + u.getPort() : "";
            return u.getProtocol() + "://" + u.getHost() + port + basePath + "/margelet/log";
        } catch (Throwable ignore) {
            return "https://margelet.yuri.lat/margelet/log";
        }
    }

    private static String enc(String value) {
        try {
            return URLEncoder.encode(value == null ? "" : value, "UTF-8");
        } catch (Throwable ignore) {
            return "";
        }
    }

    private static String readAll(InputStream in) throws Exception {
        if (in == null) {
            return "";
        }
        BufferedReader br = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8));
        StringBuilder sb = new StringBuilder();
        String line;
        while ((line = br.readLine()) != null) {
            sb.append(line).append('\n');
        }
        br.close();
        return sb.toString();
    }

    private static void pollLoop(Context app) {
        while (true) {
            HttpURLConnection conn = null;
            boolean waitBeforeNext = false;
            try {
                String device = getDeviceId(app);
                String version = "";
                try {
                    PackageInfo pi = app.getPackageManager().getPackageInfo(app.getPackageName(), 0);
                    version = pi.versionName == null ? "" : pi.versionName;
                } catch (Throwable ignore) {
                }
                String url = endpointBase() + "/poll?device=" + enc(device)
                        + "&name=" + enc(Build.MANUFACTURER + " " + Build.MODEL)
                        + "&model=" + enc(Build.MODEL)
                        + "&pkg=" + enc(app.getPackageName())
                        + "&ver=" + enc(version);
                conn = (HttpURLConnection) new URL(url).openConnection();
                conn.setConnectTimeout(10000);
                conn.setReadTimeout(35000);
                conn.setUseCaches(false);
                conn.setRequestMethod("GET");
                int code = conn.getResponseCode();
                if (code == HttpURLConnection.HTTP_OK) {
                    String body = readAll(conn.getInputStream());
                    if (!TextUtils.isEmpty(body)) {
                        JSONObject root = new JSONObject(body);
                        JSONObject req = root.optJSONObject("request");
                        if (req != null) {
                            String id = req.optString("id", req.optString("request_id", ""));
                            String message = req.optString("message", "服务器请求上传本设备的诊断日志。");
                            if (!TextUtils.isEmpty(id)) {
                                enqueuePrompt(app, id, message);
                            }
                        }
                    }
                    waitBeforeNext = true;
                } else {
                    waitBeforeNext = true;
                }
            } catch (Throwable ignore) {
                waitBeforeNext = true;
            } finally {
                if (conn != null) {
                    conn.disconnect();
                }
            }
            if (waitBeforeNext) {
                try {
                    Thread.sleep(500);
                } catch (InterruptedException ignore) {
                }
            }
        }
    }

    private static void enqueuePrompt(Context app, String requestId, String message) {
        synchronized (PROMPT_LOCK) {
            PROMPT_QUEUE.add(new String[]{requestId, message == null ? "" : message});
            if (promptRunning) {
                return;
            }
            promptRunning = true;
        }
        launchNextPrompt(app);
    }

    private static void launchNextPrompt(Context app) {
        String[] item;
        synchronized (PROMPT_LOCK) {
            item = PROMPT_QUEUE.peek();
            if (item == null) {
                promptRunning = false;
                return;
            }
        }
        final String requestId = item[0];
        final String message = item[1];
        final Context finalApp = app;
        try {
            new android.os.Handler(android.os.Looper.getMainLooper()).post(new Runnable() {
                @Override
                public void run() {
                    try {
                        Intent intent = new Intent(finalApp, MargeletLogPromptActivity.class);
                        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP | Intent.FLAG_ACTIVITY_SINGLE_TOP);
                        intent.putExtra("request_id", requestId);
                        intent.putExtra("message", message);
                        finalApp.startActivity(intent);
                    } catch (Throwable ignore) {
                        finishPrompt(finalApp);
                    }
                }
            });
        } catch (Throwable ignore) {
            finishPrompt(app);
        }
    }

    private static void finishPrompt(Context app) {
        synchronized (PROMPT_LOCK) {
            PROMPT_QUEUE.poll();
        }
        launchNextPrompt(app);
    }

    // Called by MargeletLogPromptActivity when the user taps Allow or Deny.
    public static void onUserDecision(final Context context, final String requestId, final boolean allow) {
        final Context app = context.getApplicationContext() != null ? context.getApplicationContext() : context;
        Thread t = new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    if (allow) {
                        String logs = collectLogs(app, requestId);
                        uploadLogs(app, requestId, logs);
                    } else {
                        sendDecision(app, requestId, false);
                    }
                } catch (Throwable ignore) {
                } finally {
                    finishPrompt(app);
                }
            }
        }, "MargeletLogAgentDecision");
        t.setDaemon(true);
        t.start();
    }

    private static void sendDecision(Context app, String requestId, boolean allow) throws Exception {
        String device = getDeviceId(app);
        String url = endpointBase() + "/decision?device=" + enc(device)
                + "&request_id=" + enc(requestId) + "&allow=" + (allow ? "1" : "0");
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(url).openConnection();
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(15000);
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setFixedLengthStreamingMode(0);
            conn.getOutputStream().close();
            conn.getResponseCode();
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

    private static void uploadLogs(Context app, String requestId, String logs) throws Exception {
        String device = getDeviceId(app);
        String url = endpointBase() + "/upload?device=" + enc(device) + "&request_id=" + enc(requestId);
        byte[] data = logs.getBytes(StandardCharsets.UTF_8);
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(url).openConnection();
            conn.setConnectTimeout(15000);
            conn.setReadTimeout(30000);
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type", "text/plain; charset=utf-8");
            conn.setFixedLengthStreamingMode(data.length);
            OutputStream out = conn.getOutputStream();
            out.write(data);
            out.flush();
            out.close();
            conn.getResponseCode();
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

    private static String collectLogs(Context app, String requestId) {
        StringBuilder sb = new StringBuilder();
        sb.append("=== margelet device log upload ===\n");
        sb.append("request_id=").append(requestId).append('\n');
        sb.append("time=").append(new SimpleDateFormat("yyyy-MM-dd HH:mm:ss Z", Locale.US).format(new Date())).append('\n');
        sb.append("package=").append(app.getPackageName()).append('\n');
        try {
            PackageInfo pi = app.getPackageManager().getPackageInfo(app.getPackageName(), 0);
            sb.append("version=").append(pi.versionName).append(" (").append(pi.versionCode).append(")\n");
        } catch (Throwable ignore) {
        }
        sb.append("device=").append(Build.MANUFACTURER).append(' ').append(Build.MODEL).append('\n');
        sb.append("android=").append(Build.VERSION.RELEASE).append(" sdk=").append(Build.VERSION.SDK_INT).append('\n');
        sb.append("device_id=").append(getDeviceId(app)).append('\n');
        sb.append("bootstrap=").append(MargeleTBootstrap.getBootstrapUrl()).append('\n');

        sb.append("\n=== logcat (own process) ===\n");
        String logcat = runCommand(new String[]{"logcat", "-d", "-t", "4000", "--pid=" + android.os.Process.myPid()});
        if (TextUtils.isEmpty(logcat.trim())) {
            logcat = runCommand(new String[]{"logcat", "-d", "-t", "1500"});
        }
        sb.append(logcat);

        sb.append("\n=== app files ===\n");
        try {
            File filesDir = app.getFilesDir();
            if (filesDir != null && filesDir.isDirectory()) {
                File[] files = filesDir.listFiles();
                if (files != null) {
                    for (File f : files) {
                        if (f == null) {
                            continue;
                        }
                        sb.append(f.getName()).append(f.isDirectory() ? "/" : (" (" + f.length() + " bytes)")).append('\n');
                        if (f.isFile() && f.length() > 0 && f.length() <= 256 * 1024) {
                            String name = f.getName().toLowerCase(Locale.US);
                            if (name.endsWith(".log") || name.endsWith(".txt")) {
                                sb.append("--- ").append(f.getName()).append(" ---\n");
                                sb.append(readSmallTextFile(f));
                                sb.append('\n');
                            }
                        }
                    }
                }
            }
            File prefsDir = new File(app.getApplicationInfo().dataDir, "shared_prefs");
            File bootstrapPrefs = new File(prefsDir, "margelet_bootstrap.xml");
            if (bootstrapPrefs.isFile() && bootstrapPrefs.length() <= 64 * 1024) {
                sb.append("--- shared_prefs/margelet_bootstrap.xml ---\n");
                sb.append(readSmallTextFile(bootstrapPrefs));
                sb.append('\n');
            }
        } catch (Throwable ignore) {
        }
        return sb.toString();
    }

    private static String readSmallTextFile(File file) {
        FileInputStream in = null;
        try {
            in = new FileInputStream(file);
            BufferedReader br = new BufferedReader(new InputStreamReader(in, StandardCharsets.UTF_8));
            StringBuilder sb = new StringBuilder();
            String line;
            int lines = 0;
            while ((line = br.readLine()) != null && lines < 4000) {
                sb.append(line).append('\n');
                lines++;
            }
            br.close();
            return sb.toString();
        } catch (Throwable ignore) {
            return "";
        } finally {
            if (in != null) {
                try {
                    in.close();
                } catch (Throwable ignore) {
                }
            }
        }
    }

    private static String runCommand(String[] cmd) {
        Process process = null;
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.redirectErrorStream(true);
            process = pb.start();
            StringBuilder out = new StringBuilder();
            BufferedReader br = new BufferedReader(new InputStreamReader(process.getInputStream(), StandardCharsets.UTF_8));
            String line;
            int lines = 0;
            while ((line = br.readLine()) != null && lines < 6000) {
                out.append(line).append('\n');
                lines++;
            }
            br.close();
            try {
                process.waitFor();
            } catch (Throwable ignore) {
            }
            return out.toString();
        } catch (Throwable ignore) {
            return "";
        } finally {
            if (process != null) {
                try {
                    process.destroy();
                } catch (Throwable ignore) {
                }
            }
        }
    }
}
