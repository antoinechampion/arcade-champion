#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

#[tauri::command]
fn exit_app(app: tauri::AppHandle) {
    app.exit(0);
}

fn main() {
    #[cfg(target_os = "linux")]
    {
        // Fixes WebKitGTK DMA-BUF Wayland protocol crash (Error 71) on Linux
        if std::env::var_os("__NV_DISABLE_EXPLICIT_SYNC").is_none() {
            unsafe {
                std::env::set_var("__NV_DISABLE_EXPLICIT_SYNC", "1");
            }
        }
    }

    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![exit_app])
        .setup(|app| {
            use tauri::Manager;
            if let Some(window) = app.get_webview_window("main") {
                let _ = window.set_fullscreen(true);
            }
            Ok(())
        })
        // Shown once the front-end has hidden the cursor: WebKit picks the cursor when the window
        // appears under the pointer, and otherwise only on mouse moves. The blank window cursor
        // covers the moment before WebKit picks one (set after show: no-op on a hidden window).
        .on_page_load(|webview, payload| {
            if payload.event() == tauri::webview::PageLoadEvent::Finished {
                let window = webview.window();
                let _ = window.show();
                let _ = window.set_cursor_visible(false);
            }
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_exit_app_handler() {
        let _builder = tauri::Builder::default()
            .invoke_handler(tauri::generate_handler![exit_app]);
    }
}
