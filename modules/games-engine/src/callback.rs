use std::time::{Duration, SystemTime, UNIX_EPOCH};

use reqwest::{Client, Url};
use serde::{Deserialize, Serialize};
use serde_json::Value;

pub const INTERNAL_SECRET_HEADER: &str = "x-game-internal-secret";

#[derive(Serialize)]
pub struct RankedPlayer {
    pub id: u64,
    pub name: String,
}

fn unix_seconds() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_secs()
}

#[derive(Deserialize, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub struct ChampionBroadcast {
    day: String,
    valid_until: u64,
    winner: Option<Champion>,
}

#[derive(Deserialize, Serialize, PartialEq, Eq)]
struct Champion {
    name: String,
    points: i64,
}

impl ChampionBroadcast {
    pub fn expired(&self) -> bool {
        self.valid_until <= unix_seconds()
    }
}

#[derive(Clone)]
pub struct CallbackClient {
    origin: Option<Url>,
    secret: String,
    client: Client,
}

impl CallbackClient {
    pub fn from_env() -> Result<Self, Box<dyn std::error::Error>> {
        let origin = match std::env::var("GAMES_CALLBACK_ORIGIN") {
            Ok(raw) if !raw.trim().is_empty() => {
                let url = Url::parse(raw.trim())?;
                let local = matches!(url.host_str(), Some("localhost" | "127.0.0.1" | "[::1]"));
                if url.scheme() != "https" && !(url.scheme() == "http" && local) {
                    return Err("GAMES_CALLBACK_ORIGIN must use loopback HTTP or HTTPS".into());
                }
                Some(url)
            }
            _ => None,
        };
        let secret = std::env::var("GAMES_INTERNAL_SECRET").unwrap_or_default();
        let client = Client::builder()
            .timeout(Duration::from_secs(5))
            .redirect(reqwest::redirect::Policy::none())
            .build()?;
        Ok(Self {
            origin,
            secret,
            client,
        })
    }

    pub fn configured(&self) -> bool {
        self.origin.is_some()
    }

    pub async fn save_scored_events(&self, events: Value) -> Result<(), String> {
        let Some(origin) = &self.origin else {
            return Err("GAMES_CALLBACK_ORIGIN not configured".into());
        };
        let url = origin.join("/internal/events").map_err(|e| e.to_string())?;
        let mut req = self.client.post(url).json(&events);
        if !self.secret.is_empty() {
            req = req.header(INTERNAL_SECRET_HEADER, &self.secret);
        }
        let resp = req.send().await.map_err(|e| e.to_string())?;
        if resp.status().is_success() {
            Ok(())
        } else {
            Err(format!(
                "callback /internal/events returned {}",
                resp.status()
            ))
        }
    }

    pub async fn yesterday_champion(&self) -> Result<ChampionBroadcast, String> {
        let Some(origin) = &self.origin else {
            return Err("GAMES_CALLBACK_ORIGIN not configured".into());
        };
        let url = origin
            .join("/internal/champion")
            .map_err(|e| e.to_string())?;
        let mut req = self.client.get(url);
        if !self.secret.is_empty() {
            req = req.header(INTERNAL_SECRET_HEADER, &self.secret);
        }
        let resp = req.send().await.map_err(|e| e.to_string())?;
        if !resp.status().is_success() {
            return Err(format!(
                "callback /internal/champion returned {}",
                resp.status()
            ));
        }
        resp.json().await.map_err(|e| e.to_string())
    }
}
