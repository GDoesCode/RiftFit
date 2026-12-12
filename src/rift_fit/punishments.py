"""Rules that turn in-game stats into sit-ups.

Laners are judged on CS per minute. Supports barely farm, so they are judged
on vision score per minute instead. Both rules top out at 10 sit-ups for a
game with nothing to show (0 CS/min or 0 vision/min).
"""
from config import (
    CS_PUNISHMENT_MULTIPLIER,
    CS_PER_MIN_TARGET,
    VISION_PUNISHMENT_MULTIPLIER,
    VISION_PER_MIN_TARGET,
)

SUPPORT_POSITIONS = {"UTILITY", "SUPPORT"}


def is_support(position):
    """True for Riot's support position names (match-v5 and the live client both use UTILITY)."""
    return (position or "").upper() in SUPPORT_POSITIONS


def participant_position(participant):
    """match-v5 teamPosition is the most reliable role; individualPosition is the fallback."""
    return participant.get("teamPosition") or participant.get("individualPosition") or ""


def cs_situps(cs_per_min):
    """One sit-up for every CS/min below the target (10 by default)."""
    return max(0, CS_PER_MIN_TARGET - int(cs_per_min)) * CS_PUNISHMENT_MULTIPLIER


def vision_situps(vision_per_min):
    """Sit-ups for every vision score per minute below the support target (2.5 by default).

    With the default multiplier of 4, each missing 0.25 vision/min costs one sit-up,
    so a support at 1.5 vision/min owes 4, about what a laner at 6 CS/min owes.
    """
    missing = max(0.0, VISION_PER_MIN_TARGET - vision_per_min)
    return int(round(missing * VISION_PUNISHMENT_MULTIPLIER))


def situps_for(position, cs_per_min, vision_per_min):
    """Pick the rule that fits the role. Returns (situps, basis) where basis is "vision" or "cs"."""
    if is_support(position):
        return vision_situps(vision_per_min), "vision"
    return cs_situps(cs_per_min), "cs"
