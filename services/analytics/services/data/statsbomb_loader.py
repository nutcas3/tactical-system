from typing import Dict, List, Optional
import pandas as pd
from kloppy import statsbomb
from statsbombpy import sb


class StatsBombLoader:
    def __init__(self):
        self.competitions_cache = None

    def get_competitions(self) -> pd.DataFrame:
        if self.competitions_cache is None:
            self.competitions_cache = sb.competitions()
        return self.competitions_cache

    def get_matches(self, competition_id: int, season_id: int) -> pd.DataFrame:
        return sb.matches(competition_id=competition_id, season_id=season_id)

    def get_events(self, match_id: int) -> pd.DataFrame:
        return sb.events(match_id=match_id)

    def get_lineups(self, match_id: int) -> pd.DataFrame:
        return sb.lineups(match_id=match_id)

    def load_match_dataset(self, match_id: int):
        return statsbomb.load_open_data(match_id=match_id)

    def get_player_stats(self, match_id: int) -> Dict[str, Dict]:
        events = self.get_events(match_id)
        
        player_stats = {}
        
        for _, event in events.iterrows():
            player_id = event.get('player_id')
            if not player_id:
                continue
                
            if player_id not in player_stats:
                player_stats[player_id] = {
                    'player_name': event.get('player'),
                    'passes': 0,
                    'shots': 0,
                    'dribbles': 0,
                    'tackles': 0,
                    'interceptions': 0,
                }
            
            event_type = event.get('type', {}).get('name', '')
            
            if event_type == 'Pass':
                player_stats[player_id]['passes'] += 1
            elif event_type == 'Shot':
                player_stats[player_id]['shots'] += 1
            elif event_type == 'Dribble':
                player_stats[player_id]['dribbles'] += 1
            elif event_type == 'Tackle':
                player_stats[player_id]['tackles'] += 1
            elif event_type == 'Interception':
                player_stats[player_id]['interceptions'] += 1
        
        return player_stats

    def convert_coordinates(self, x: float, y: float) -> tuple[float, float]:
        x_meters = (x / 120.0) * 105.0
        y_meters = (y / 80.0) * 68.0
        return x_meters, y_meters

    def get_shot_data(self, match_id: int) -> List[Dict]:
        events = self.get_events(match_id)
        shots = events[events['type'].apply(lambda x: x.get('name') == 'Shot')]
        
        shot_data = []
        for _, shot in shots.iterrows():
            location = shot.get('location', [0, 0])
            x, y = self.convert_coordinates(location[0], location[1])
            
            shot_info = {
                'x': x,
                'y': y,
                'player': shot.get('player'),
                'team': shot.get('team'),
                'minute': shot.get('minute'),
                'outcome': shot.get('shot', {}).get('outcome', {}).get('name'),
                'body_part': shot.get('shot', {}).get('body_part', {}).get('name'),
                'technique': shot.get('shot', {}).get('technique', {}).get('name'),
                'statsbomb_xg': shot.get('shot', {}).get('statsbomb_xg'),
            }
            shot_data.append(shot_info)
        
        return shot_data

    def search_world_cup_matches(self, year: int = 2022) -> pd.DataFrame:
        competitions = self.get_competitions()
        wc = competitions[
            (competitions['competition_name'] == 'FIFA World Cup') &
            (competitions['season_name'].str.contains(str(year)))
        ]
        
        if wc.empty:
            return pd.DataFrame()
        
        comp_id = wc.iloc[0]['competition_id']
        season_id = wc.iloc[0]['season_id']
        
        return self.get_matches(comp_id, season_id)
