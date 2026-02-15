from typing import Dict, List, Optional, Union
import pandas as pd
from enum import Enum

from .statsbomb_loader import StatsBombLoader
from .datahub_loader import DataHubLoader
from .fbref_loader import FBrefLoader


class DataSource(str, Enum):
    STATSBOMB = "statsbomb"
    DATAHUB = "datahub"
    FBREF = "fbref"
    OPTA = "opta"


class UnifiedDataAdapter:
    def __init__(self):
        self.statsbomb = StatsBombLoader()
        self.datahub = DataHubLoader()
        self.fbref = None  # Lazy load
        self._active_source = DataSource.STATSBOMB

    def set_active_source(self, source: DataSource):
        self._active_source = source

    def get_active_source(self) -> DataSource:
        return self._active_source

    def initialize_fbref(self, leagues: Optional[List[str]] = None, seasons: Optional[List[str]] = None):
        self.fbref = FBrefLoader(leagues=leagues, seasons=seasons)

    def get_match_events(self, match_id: Union[int, str], source: Optional[DataSource] = None) -> pd.DataFrame:
        source = source or self._active_source

        if source == DataSource.STATSBOMB:
            return self.statsbomb.get_events(int(match_id))
        elif source == DataSource.FBREF:
            if self.fbref is None:
                raise ValueError("FBref not initialized. Call initialize_fbref() first.")
            return self.fbref.get_match_events(str(match_id))
        else:
            raise ValueError(f"Source {source} does not support event data")

    def get_shot_data(self, match_id: Union[int, str], source: Optional[DataSource] = None) -> List[Dict]:
        source = source or self._active_source

        if source == DataSource.STATSBOMB:
            return self.statsbomb.get_shot_data(int(match_id))
        elif source == DataSource.FBREF:
            if self.fbref is None:
                raise ValueError("FBref not initialized. Call initialize_fbref() first.")
            shots_df = self.fbref.get_shot_events(str(match_id))
            return shots_df.to_dict('records')
        else:
            raise ValueError(f"Source {source} does not support shot data")

    def get_player_stats(self, 
                        player_name: Optional[str] = None,
                        team: Optional[str] = None,
                        source: Optional[DataSource] = None) -> pd.DataFrame:
        source = source or self._active_source

        if source == DataSource.FBREF:
            if self.fbref is None:
                raise ValueError("FBref not initialized. Call initialize_fbref() first.")
            
            stats = self.fbref.get_player_season_stats()
            
            if player_name:
                stats = stats[stats['player'] == player_name]
            if team:
                stats = stats[stats['team'] == team]
            
            return stats
        else:
            raise ValueError(f"Source {source} does not support player stats")

    def get_team_stats(self, 
                      team: str,
                      league: Optional[str] = None,
                      season: Optional[str] = None,
                      source: Optional[DataSource] = None) -> Dict:
        source = source or self._active_source

        if source == DataSource.DATAHUB:
            if not league:
                raise ValueError("League required for DataHub source")
            return self.datahub.calculate_team_stats(league, team, season)
        elif source == DataSource.FBREF:
            if self.fbref is None:
                raise ValueError("FBref not initialized. Call initialize_fbref() first.")
            
            team_stats = self.fbref.get_team_season_stats()
            team_data = team_stats[team_stats['team'] == team]
            
            if team_data.empty:
                return {}
            
            return team_data.iloc[0].to_dict()
        else:
            raise ValueError(f"Source {source} does not support team stats")

    def get_league_table(self, 
                        league: str,
                        season: Optional[str] = None,
                        source: Optional[DataSource] = None) -> pd.DataFrame:

        source = source or self._active_source

        if source == DataSource.DATAHUB:
            return self.datahub.get_league_table(league, season)
        else:
            raise ValueError(f"Source {source} does not support league tables")

    def search_competitions(self, source: Optional[DataSource] = None) -> pd.DataFrame:
        source = source or self._active_source

        if source == DataSource.STATSBOMB:
            return self.statsbomb.get_competitions()
        else:
            raise ValueError(f"Source {source} does not support competition search")

    def get_xg_data(self, 
                   match_id: Optional[Union[int, str]] = None,
                   player_name: Optional[str] = None,
                   source: Optional[DataSource] = None) -> Union[List[Dict], pd.DataFrame]:
        source = source or self._active_source

        if match_id:
            return self.get_shot_data(match_id, source)
        elif player_name and source == DataSource.FBREF:
            if self.fbref is None:
                raise ValueError("FBref not initialized. Call initialize_fbref() first.")
            return self.fbref.get_player_xg_stats()
        else:
            raise ValueError("Either match_id or player_name (with FBref) required")

    def get_available_sources(self) -> List[str]:
        sources = [DataSource.STATSBOMB.value, DataSource.DATAHUB.value]
        
        if self.fbref is not None:
            sources.append(DataSource.FBREF.value)
        
        return sources

    def get_source_info(self, source: DataSource) -> Dict:
        info = {
            DataSource.STATSBOMB: {
                "name": "StatsBomb Open Data",
                "type": "events",
                "coverage": "3,000+ matches",
                "features": ["events", "shots", "lineups", "360_data"],
                "cost": "free",
                "quality": "elite",
            },
            DataSource.DATAHUB: {
                "name": "DataHub Football Collections",
                "type": "results",
                "coverage": "1993-2025 (5 leagues)",
                "features": ["match_results", "league_tables", "team_stats"],
                "cost": "free",
                "quality": "good",
            },
            DataSource.FBREF: {
                "name": "FBref via SoccerData",
                "type": "stats",
                "coverage": "50+ leagues, current season",
                "features": ["player_stats", "team_stats", "xg", "shots", "advanced_metrics"],
                "cost": "free",
                "quality": "elite",
            },
            DataSource.OPTA: {
                "name": "Opta F24",
                "type": "events",
                "coverage": "all leagues, live",
                "features": ["events", "tracking", "real_time"],
                "cost": "$100k+/year",
                "quality": "elite",
            },
        }
        
        return info.get(source, {})

    def compare_sources(self) -> pd.DataFrame:
        sources = [DataSource.STATSBOMB, DataSource.DATAHUB, DataSource.FBREF, DataSource.OPTA]
        
        comparison = []
        for source in sources:
            info = self.get_source_info(source)
            comparison.append({
                "source": source.value,
                "name": info.get("name"),
                "type": info.get("type"),
                "coverage": info.get("coverage"),
                "cost": info.get("cost"),
                "quality": info.get("quality"),
            })
        
        return pd.DataFrame(comparison)
