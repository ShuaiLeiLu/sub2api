use std::{
    fs::{self, File},
    io::{self, Write},
    path::PathBuf,
    sync::{Arc, Mutex},
    time::{Duration, SystemTime, UNIX_EPOCH},
};

use serde_json::{Value, json};

use crate::{
    callback::{CallbackClient, RankedPlayer},
    game::{Profile, random_token},
};

pub(crate) fn timestamp() -> u64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_millis() as u64
}

#[derive(Clone)]
pub struct Archive {
    dir: Arc<PathBuf>,
    pub instance: String,
    unsaved: Arc<Mutex<Vec<(String, Value)>>>,
}

impl Archive {
    pub fn open() -> io::Result<Self> {
        let dir = PathBuf::from(
            std::env::var_os("GAMES_HISTORY_DIR")
                .or_else(|| std::env::var_os("WZQ_HISTORY_DIR"))
                .unwrap_or_else(|| "data/history-outbox".into()),
        );
        let instance = std::env::var("GAMES_INSTANCE_ID")
            .ok()
            .filter(|s| !s.trim().is_empty())
            .unwrap_or_else(|| random_token(16));
        Self::open_in(dir, instance)
    }

    fn open_in(dir: PathBuf, instance: String) -> io::Result<Self> {
        fs::create_dir_all(&dir)?;
        let archive = Self {
            dir: Arc::new(dir),
            instance,
            unsaved: Default::default(),
        };
        let probe = archive.dir.join(format!("{}.probe", archive.instance));
        File::create(&probe)?.sync_all()?;
        fs::remove_file(probe)?;
        Ok(archive)
    }

    fn save(&self, name: &str, event: &Value) -> io::Result<()> {
        let path = self.dir.join(name);
        let temp = path.with_extension("tmp");
        let mut file = File::create(&temp)?;
        serde_json::to_writer(&mut file, event)?;
        file.flush()?;
        file.sync_all()?;
        drop(file);
        fs::rename(temp, path)?;
        #[cfg(unix)]
        File::open(self.dir.as_ref())?.sync_all()?;
        Ok(())
    }

    fn enqueue(&self, name: String, event: Value) {
        if let Err(error) = self.save(&name, &event) {
            eprintln!("history outbox: {error}");
            self.unsaved.lock().unwrap().push((name, event));
        }
    }

    pub fn register_account(&self, profile: &Profile, at: u64) {
        self.enqueue(
            format!("account-{}.json", random_token(16)),
            json!({"account":{"id":profile.id,"name":profile.username},"at":at}),
        );
    }

    fn batch(&self) -> io::Result<Vec<(PathBuf, Value)>> {
        self.unsaved
            .lock()
            .unwrap()
            .retain(|(name, event)| self.save(name, event).is_err());
        let mut batch = Vec::new();
        for entry in fs::read_dir(self.dir.as_ref())? {
            let path = entry?.path();
            if path.extension() != Some("json".as_ref()) {
                continue;
            }
            let event = serde_json::from_reader(File::open(&path)?)?;
            batch.push((path, event));
            if batch.len() == 100 {
                break;
            }
        }
        Ok(batch)
    }

    pub async fn sync(self, callback: CallbackClient) {
        let mut retry = 1;
        loop {
            if !callback.configured() {
                tokio::time::sleep(Duration::from_secs(5)).await;
                continue;
            }
            let result: Result<bool, String> = async {
                let archive = self.clone();
                let batch = tokio::task::spawn_blocking(move || archive.batch())
                    .await
                    .map_err(|e| e.to_string())?
                    .map_err(|e| e.to_string())?;
                if batch.is_empty() {
                    return Ok(false);
                }
                let events: Vec<_> = batch.iter().map(|(_, e)| e).collect();
                callback.save_scored_events(json!(events)).await?;
                for (path, _) in batch {
                    fs::remove_file(path).map_err(|e| e.to_string())?;
                }
                Ok(true)
            }
            .await;
            match result {
                Ok(true) => {
                    retry = 1;
                    continue;
                }
                Ok(false) => retry = 1,
                Err(error) => {
                    if retry == 1 {
                        eprintln!("game history sync: {error}");
                    }
                    retry = (retry * 2).min(30);
                }
            }
            tokio::time::sleep(Duration::from_secs(retry)).await;
        }
    }
}

#[derive(Default)]
pub struct Journal {
    log: Option<GameLog>,
    pub(crate) ranked_players: Vec<Option<RankedPlayer>>,
}

struct GameLog {
    archive: Archive,
    id: String,
    meta: Value,
    seq: u64,
}

impl Journal {
    pub fn start(
        archive: Option<&Archive>,
        id: &str,
        game: &str,
        room: &str,
        names: Vec<String>,
        mode: &str,
    ) -> Self {
        let mut journal = Self {
            log: archive.map(|a| GameLog {
                archive: a.clone(),
                id: id.into(),
                seq: 0,
                meta: json!({
                    "id": id,
                    "game": game,
                    "room": room,
                    "players": names,
                    "mode": mode,
                    "start": timestamp(),
                    "instance": a.instance
                }),
            }),
            ranked_players: Vec::new(),
        };
        journal.event(None, "开局", Value::Null);
        journal
    }

    pub fn rank<const N: usize>(&mut self, players: [Option<RankedPlayer>; N]) {
        if players.iter().any(Option::is_some) {
            self.ranked_players = Vec::from(players);
        }
    }

    pub fn event(&mut self, seat: Option<usize>, action: &str, detail: Value) {
        self.append(seat, action, detail, None);
    }

    pub fn finish(&mut self, result: &str, detail: Value) {
        self.append(None, result, detail, Some("finished"));
        self.log = None;
    }

    pub fn abandon(&mut self) {
        self.append(
            None,
            "玩家全部离桌，牌局中止",
            Value::Null,
            Some("interrupted"),
        );
        self.log = None;
    }

    fn append(&mut self, seat: Option<usize>, action: &str, detail: Value, status: Option<&str>) {
        let Some(log) = &mut self.log else {
            return;
        };
        let mut event = json!({
            "match": log.meta,
            "seq": log.seq,
            "at": timestamp(),
            "seat": seat,
            "action": action,
            "detail": detail,
            "status": status
        });
        if status == Some("finished") && !self.ranked_players.is_empty() {
            event["rankedPlayers"] = json!(self.ranked_players);
        }
        log.archive
            .enqueue(format!("{}-{:06}.json", log.id, log.seq), event);
        log.seq += 1;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn pending_events_survive_restart_and_finish_only_once() {
        let dir = std::env::temp_dir().join(format!("games-history-{}", random_token(8)));
        let archive = Archive::open_in(dir.clone(), random_token(16)).unwrap();
        let mut journal = Journal::start(
            Some(&archive),
            "0123456789abcdef0123456789abcdef",
            "gomoku",
            "1001",
            vec!["黑".into(), "白".into()],
            "标准",
        );
        journal.event(Some(0), "落子", json!({"point": 112}));
        journal.finish("黑棋获胜", json!({"winner": 1, "reason": "five"}));
        journal.finish("黑棋获胜", json!({"winner": 1, "reason": "five"}));

        let reopened = Archive::open_in(dir.clone(), random_token(16)).unwrap();
        let batch = reopened.batch().unwrap();
        assert_eq!(batch.len(), 3);
        let actions: Vec<_> = batch
            .iter()
            .map(|(_, e)| e["action"].as_str().unwrap())
            .collect();
        assert!(actions.contains(&"开局"));
        assert!(actions.contains(&"落子"));
        assert!(actions.contains(&"黑棋获胜"));
        fs::remove_dir_all(dir).unwrap();
    }
}
