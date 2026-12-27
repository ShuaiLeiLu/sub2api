mod callback;
mod ddz;
mod game;
mod go;
mod history;
mod junqi;
mod xiangqi;

use std::{
    convert::Infallible,
    sync::{Arc, Mutex},
    time::Duration,
};

use axum::{
    Json, Router,
    extract::{DefaultBodyLimit, Query, State},
    http::{HeaderMap, HeaderValue, StatusCode, header},
    response::{
        IntoResponse, Response, Sse,
        sse::{Event, KeepAlive},
    },
    routing::{get, post},
};
use serde::Deserialize;
use serde_json::{Value, json};

use callback::{CallbackClient, INTERNAL_SECRET_HEADER};
use game::{Profile, Store};

const PROFILE_HEADER: &str = "x-game-user-profile";

struct ApiError(StatusCode, &'static str);

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        (self.0, Json(json!({"error": self.1}))).into_response()
    }
}

const EXPIRED: ApiError = ApiError(StatusCode::UNAUTHORIZED, "连接已过期，请刷新后重试。");

#[derive(Clone)]
struct App {
    store: Arc<Mutex<Store>>,
    internal_secret: String,
}

fn verify_internal(app: &App, headers: &HeaderMap) -> Result<(), ApiError> {
    if app.internal_secret.is_empty() {
        return Ok(());
    }
    let provided = headers
        .get(INTERNAL_SECRET_HEADER)
        .and_then(|v| v.to_str().ok())
        .unwrap_or_default();
    if provided.as_bytes() == app.internal_secret.as_bytes() {
        Ok(())
    } else {
        Err(ApiError(StatusCode::FORBIDDEN, "禁止直接访问内部引擎。"))
    }
}

fn decode_base64(input: &str) -> Option<Vec<u8>> {
    fn val(b: u8) -> Option<u8> {
        match b {
            b'A'..=b'Z' => Some(b - b'A'),
            b'a'..=b'z' => Some(b - b'a' + 26),
            b'0'..=b'9' => Some(b - b'0' + 52),
            b'+' => Some(62),
            b'/' => Some(63),
            _ => None,
        }
    }
    let bytes: Vec<u8> = input.bytes().filter(|b| !b.is_ascii_whitespace()).collect();
    if bytes.is_empty() || bytes.len() % 4 != 0 {
        return None;
    }
    let mut out = Vec::with_capacity(bytes.len() / 4 * 3);
    for chunk in bytes.chunks_exact(4) {
        let a = val(chunk[0])?;
        let b = val(chunk[1])?;
        out.push((a << 2) | (b >> 4));
        if chunk[2] != b'=' {
            let c = val(chunk[2])?;
            out.push((b << 4) | (c >> 2));
            if chunk[3] != b'=' {
                let d = val(chunk[3])?;
                out.push((c << 6) | d);
            }
        }
    }
    Some(out)
}

fn verified_profile(headers: &HeaderMap) -> Option<Profile> {
    let raw = headers.get(PROFILE_HEADER)?.to_str().ok()?.trim();
    if raw.is_empty() {
        return None;
    }
    let decoded = decode_base64(raw)?;
    serde_json::from_slice::<Profile>(&decoded).ok()
}

fn player_token(headers: &HeaderMap) -> Option<&str> {
    headers
        .get(header::AUTHORIZATION)?
        .to_str()
        .ok()?
        .strip_prefix("Bearer ")
}

async fn session(
    State(app): State<App>,
    headers: HeaderMap,
    Json(data): Json<Value>,
) -> Result<Json<Value>, ApiError> {
    verify_internal(&app, &headers)?;
    let profile = verified_profile(&headers);
    let token = app
        .store
        .lock()
        .unwrap()
        .session(data["token"].as_str(), profile);
    Ok(Json(json!({ "token": token })))
}

async fn action(
    State(app): State<App>,
    headers: HeaderMap,
    Json(data): Json<Value>,
) -> Result<Json<Value>, ApiError> {
    verify_internal(&app, &headers)?;
    let token = player_token(&headers).ok_or(EXPIRED)?;
    let profile = verified_profile(&headers);
    let mut store = app.store.lock().unwrap();
    if !store.authorized(token, profile.as_ref()) {
        return Err(EXPIRED);
    }
    if !store.online(token) {
        return Err(ApiError(StatusCode::CONFLICT, "正在重新连接棋室，请稍候。"));
    }
    match store.command(token, &data) {
        Ok(room) => {
            store.publish(room.as_deref());
            Ok(Json(json!({ "ok": true })))
        }
        Err(message) => {
            if message == "落子时间已用完。" {
                store.publish(None);
            }
            Err(ApiError(StatusCode::BAD_REQUEST, message))
        }
    }
}

#[derive(Deserialize)]
struct StreamQuery {
    token: Option<String>,
}

struct ConnectionGuard {
    store: Arc<Mutex<Store>>,
    token: String,
    connection: u64,
}

impl Drop for ConnectionGuard {
    fn drop(&mut self) {
        self.store
            .lock()
            .unwrap()
            .disconnect(&self.token, self.connection);
    }
}

async fn events(
    State(app): State<App>,
    headers: HeaderMap,
    Query(query): Query<StreamQuery>,
) -> Response {
    if let Err(err) = verify_internal(&app, &headers) {
        return err.into_response();
    }
    let Some(token) = query
        .token
        .filter(|token| app.store.lock().unwrap().has_player(token))
    else {
        return StatusCode::UNAUTHORIZED.into_response();
    };
    let (connection, mut receiver) = app.store.lock().unwrap().connect(&token);
    let guard = ConnectionGuard {
        store: app.store.clone(),
        token,
        connection,
    };
    let stream = async_stream::stream! {
        let _guard = guard;
        let first = receiver.borrow_and_update().clone();
        yield Ok::<Event, Infallible>(Event::default().data(first));
        while receiver.changed().await.is_ok() {
            let snapshot = receiver.borrow_and_update().clone();
            yield Ok::<Event, Infallible>(Event::default().data(snapshot));
        }
    };
    let mut response = Sse::new(stream)
        .keep_alive(
            KeepAlive::new()
                .interval(Duration::from_secs(15))
                .text("keep-alive"),
        )
        .into_response();
    response.headers_mut().insert(
        header::CACHE_CONTROL,
        HeaderValue::from_static("no-cache, no-transform"),
    );
    response
        .headers_mut()
        .insert("x-accel-buffering", HeaderValue::from_static("no"));
    response
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    go::check_engine()?;
    xiangqi::check_engine()?;
    let address = std::env::var("HOST").unwrap_or_else(|_| "127.0.0.1".into());
    let port = std::env::var("PORT")
        .unwrap_or_else(|_| "3041".into())
        .parse::<u16>()?;
    let internal_secret = std::env::var("GAMES_INTERNAL_SECRET").unwrap_or_default();
    let callback = CallbackClient::from_env()?;
    let archive = history::Archive::open()?;

    let mut store = Store::new();
    store.archive = Some(archive.clone());
    let app = App {
        store: Arc::new(Mutex::new(store)),
        internal_secret,
    };

    tokio::spawn(archive.sync(callback.clone()));

    let champion_app = app.clone();
    tokio::spawn(async move {
        let mut refresh = tokio::time::interval(Duration::from_secs(15));
        refresh.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
        let mut unavailable = false;
        loop {
            refresh.tick().await;
            if !callback.configured() {
                continue;
            }
            match callback.yesterday_champion().await {
                Ok(champion) => {
                    unavailable = false;
                    champion_app.store.lock().unwrap().set_champion(champion);
                }
                Err(error) if !unavailable => {
                    unavailable = true;
                    eprintln!("champion refresh failed: {error}");
                }
                Err(_) => (),
            }
        }
    });

    let store_tick = app.store.clone();
    tokio::spawn(async move {
        let mut tick = tokio::time::interval(Duration::from_millis(100));
        tick.set_missed_tick_behavior(tokio::time::MissedTickBehavior::Skip);
        loop {
            tick.tick().await;
            store_tick.lock().unwrap().tick();
        }
    });

    let routes = Router::new()
        .route("/healthz", get(|| async { Json(json!({"ok": true})) }))
        .route("/internal/session", post(session))
        .route("/internal/action", post(action))
        .route("/internal/events", get(events))
        .layer(DefaultBodyLimit::max(8192))
        .with_state(app);

    let listener = tokio::net::TcpListener::bind((address.as_str(), port)).await?;
    println!(
        "Sub2API Games Engine listening on http://{}:{}",
        address,
        listener.local_addr()?.port()
    );
    axum::serve(listener, routes).await?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn decodes_utf8_profile_from_base64() {
        // {"id":7,"username":"小明","avatar":"","admin":true}
        let encoded = "eyJpZCI6NywidXNlcm5hbWUiOiLlsI/mmI4iLCJhdmF0YXIiOiIiLCJhZG1pbiI6dHJ1ZX0=";
        let mut headers = HeaderMap::new();
        headers.insert(PROFILE_HEADER, HeaderValue::from_static(encoded));
        let profile = verified_profile(&headers).expect("valid profile");
        assert_eq!(profile.id, 7);
        assert_eq!(profile.username, "小明");
        assert!(profile.admin);
    }
}
