package org.telegram.messenger;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.DialogInterface;
import android.os.Bundle;
import android.text.TextUtils;

// Dialog shown when the Margelet server asks this device to upload diagnostic logs.
public class MargeletLogPromptActivity extends Activity {

    private boolean handled = false;
    private String requestId;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        requestId = getIntent() != null ? getIntent().getStringExtra("request_id") : null;
        String message = getIntent() != null ? getIntent().getStringExtra("message") : null;
        if (TextUtils.isEmpty(requestId)) {
            finish();
            return;
        }
        if (TextUtils.isEmpty(message)) {
            message = "服务器请求上传本设备的诊断日志。";
        }
        AlertDialog.Builder builder = new AlertDialog.Builder(this);
        builder.setTitle("margelet 服务器请求日志");
        builder.setMessage(message + "\n\n是否允许将本设备的诊断日志上传到服务器？");
        builder.setCancelable(false);
        builder.setPositiveButton("允许", new DialogInterface.OnClickListener() {
            @Override
            public void onClick(DialogInterface dialog, int which) {
                handled = true;
                MargeletLogAgent.onUserDecision(MargeletLogPromptActivity.this, requestId, true);
                finish();
            }
        });
        builder.setNegativeButton("拒绝", new DialogInterface.OnClickListener() {
            @Override
            public void onClick(DialogInterface dialog, int which) {
                handled = true;
                MargeletLogAgent.onUserDecision(MargeletLogPromptActivity.this, requestId, false);
                finish();
            }
        });
        AlertDialog dialog = builder.create();
        dialog.setCanceledOnTouchOutside(false);
        dialog.show();
    }
}
