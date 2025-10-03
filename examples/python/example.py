from lantern.config import load_config
from lantern.logger import get_logger

cfg = load_config("../../config.example.json")
log = get_logger(cfg, "demo")
log.info("Lantern started", extra={"extra": {"trace.id":"abc123","user.id":"u-42"}})
