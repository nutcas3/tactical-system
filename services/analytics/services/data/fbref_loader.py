from typing import Dict, List, Optional
import pandas as pd
import soccerdata as sd


class FBrefLoader:
    def __init__(self, leagues: Optional[List[str]] = None, seasons: Optional[List[str]] = None):
        self.leagues = leagues or ['ENG-Premier League']
        self.seasons = seasons or ['2024-2025']
        self.fbref = sd.FBref(leagues=self.leagues, seasons=self.seasons)

    def get_team_season_stats(self, stat_type: str = 'standard') -> pd.DataFrame:
        return self.fbref.read_team_season_stats(stat_type=stat_type)

    def get_player_season_stats(self, stat_type: str = 'standard') -> pd.DataFrame:
        return self.fbref.read_player_season_stats(stat_type=stat_type)

    def get_schedule(self) -> pd.DataFrame:

        return self.fbref.read_schedule()

    def get_match_events(self, match_id: str) -> pd.DataFrame:
        return self.fbref.read_events(match_id=match_id)

    def get_shot_events(self, match_id: str) -> pd.DataFrame:
        return self.fbref.read_shot_events(match_id=match_id)

    def get_lineup(self, match_id: str) -> pd.DataFrame:
        return self.fbref.read_lineup(match_id=match_id)

    def get_player_xg_stats(self) -> pd.DataFrame:
        stats = self.get_player_season_stats(stat_type='shooting')
        
        if 'xG' in stats.columns and 'xAG' in stats.columns:
            return stats[['player', 'team', 'xG', 'xAG', 'Gls', 'Ast']].copy()
        
        return stats

    def get_pressing_stats(self) -> pd.DataFrame:
        try:
            stats = self.get_player_season_stats(stat_type='defense')
            
            pressing_cols = [col for col in stats.columns if 'Press' in col or 'Tkl' in col]
            base_cols = ['player', 'team', 'position']
            
            available_cols = [col for col in base_cols + pressing_cols if col in stats.columns]
            
            return stats[available_cols].copy()
        except Exception:
            return pd.DataFrame()

    def get_passing_stats(self) -> pd.DataFrame:
        return self.get_player_season_stats(stat_type='passing')

    def get_top_scorers(self, n: int = 10) -> pd.DataFrame:
        stats = self.get_player_season_stats(stat_type='standard')
        
        if 'Gls' in stats.columns:
            return stats.nlargest(n, 'Gls')[['player', 'team', 'Gls', 'Ast', 'MP']].copy()
        
        return stats.head(n)

    def get_top_assisters(self, n: int = 10) -> pd.DataFrame:
        stats = self.get_player_season_stats(stat_type='standard')
        
        if 'Ast' in stats.columns:
            return stats.nlargest(n, 'Ast')[['player', 'team', 'Ast', 'Gls', 'MP']].copy()
        
        return stats.head(n)

    def get_player_profile(self, player_name: str) -> Dict:
        profile = {}
        
        stat_types = ['standard', 'shooting', 'passing', 'defense', 'possession']
        
        for stat_type in stat_types:
            try:
                stats = self.get_player_season_stats(stat_type=stat_type)
                player_stats = stats[stats['player'] == player_name]
                
                if not player_stats.empty:
                    profile[stat_type] = player_stats.iloc[0].to_dict()
            except Exception:
                continue
        
        return profile

    def compare_players(self, player_names: List[str], stat_type: str = 'standard') -> pd.DataFrame:
        stats = self.get_player_season_stats(stat_type=stat_type)
        return stats[stats['player'].isin(player_names)].copy()

    def get_team_xg_performance(self) -> pd.DataFrame:
        shooting = self.get_team_season_stats(stat_type='shooting')
        
        if 'xG' in shooting.columns and 'Gls' in shooting.columns:
            shooting['xG_diff'] = shooting['Gls'] - shooting['xG']
            shooting['xG_performance'] = (shooting['Gls'] / shooting['xG'] * 100).round(1)
            
            return shooting[['team', 'Gls', 'xG', 'xG_diff', 'xG_performance']].copy()
        
        return shooting

    def get_shot_locations_analysis(self, match_id: str) -> Dict:
        shots = self.get_shot_events(match_id)
        
        if shots.empty:
            return {}
        
        analysis = {
            'total_shots': len(shots),
            'shots_on_target': len(shots[shots.get('outcome', '') == 'Goal']) if 'outcome' in shots else 0,
            'avg_distance': shots['distance'].mean() if 'distance' in shots else None,
            'shots_by_zone': {},
        }
        
        # Categorize shots by zone if coordinates available
        if 'x' in shots.columns and 'y' in shots.columns:
            shots['zone'] = shots.apply(self._categorize_shot_zone, axis=1)
            analysis['shots_by_zone'] = shots['zone'].value_counts().to_dict()
        
        return analysis

    @staticmethod
    def _categorize_shot_zone(row) -> str:
        x, y = row.get('x', 0), row.get('y', 0)
        
        # Assuming pitch coordinates (adjust based on FBref format)
        if x > 88:  # Close to goal
            if 36 < y < 64:  # Central
                return 'six_yard_box'
            else:
                return 'penalty_area_wide'
        elif x > 75:
            if 36 < y < 64:
                return 'penalty_area_central'
            else:
                return 'penalty_area_wide'
        else:
            return 'outside_box'
