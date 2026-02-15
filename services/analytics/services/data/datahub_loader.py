from typing import Dict, List, Optional
import pandas as pd
from datapackage import Package


class DataHubLoader:
    LEAGUE_URLS = {
        'premier_league': 'https://datahub.io/core/english-premier-league',
        'la_liga': 'https://datahub.io/core/spanish-la-liga',
        'serie_a': 'https://datahub.io/core/italian-serie-a',
        'bundesliga': 'https://datahub.io/core/german-bundesliga',
        'ligue_1': 'https://datahub.io/core/french-ligue-1',
    }

    def __init__(self):
        self.cache = {}

    def load_league_data(self, league: str) -> pd.DataFrame:
        if league not in self.LEAGUE_URLS:
            raise ValueError(
                f"League '{league}' not supported. "
                f"Available: {list(self.LEAGUE_URLS.keys())}"
            )
        
        if league in self.cache:
            return self.cache[league]
        
        package = Package(self.LEAGUE_URLS[league])
        
        # Get the main data resource
        for resource in package.resources:
            if resource.descriptor.get('name') in ['data', 'season-2425', 'all-seasons']:
                data = pd.DataFrame(resource.read(keyed=True))
                self.cache[league] = data
                return data
        
        # Fallback: use first resource
        data = pd.DataFrame(package.resources[0].read(keyed=True))
        self.cache[league] = data
        return data

    def get_season_data(self, league: str, season: str) -> pd.DataFrame:
        data = self.load_league_data(league)
        
        # Try to filter by season if column exists
        if 'Season' in data.columns:
            return data[data['Season'] == season]
        
        # Fallback: filter by date range
        if 'Date' in data.columns:
            data['Date'] = pd.to_datetime(data['Date'])
            start_year = int(season.split('-')[0])
            start_date = pd.Timestamp(f'{start_year}-08-01')
            end_date = pd.Timestamp(f'{start_year + 1}-07-31')
            return data[(data['Date'] >= start_date) & (data['Date'] <= end_date)]
        
        return data

    def get_team_matches(self, league: str, team: str) -> pd.DataFrame:
        data = self.load_league_data(league)
        return data[
            (data['HomeTeam'] == team) | (data['AwayTeam'] == team)
        ]

    def calculate_team_stats(self, league: str, team: str, season: Optional[str] = None) -> Dict:
        if season:
            data = self.get_season_data(league, season)
            matches = data[
                (data['HomeTeam'] == team) | (data['AwayTeam'] == team)
            ]
        else:
            matches = self.get_team_matches(league, team)
        
        home_matches = matches[matches['HomeTeam'] == team]
        away_matches = matches[matches['AwayTeam'] == team]
        
        # Calculate wins, draws, losses
        home_wins = len(home_matches[home_matches['FTR'] == 'H'])
        home_draws = len(home_matches[home_matches['FTR'] == 'D'])
        home_losses = len(home_matches[home_matches['FTR'] == 'A'])
        
        away_wins = len(away_matches[away_matches['FTR'] == 'A'])
        away_draws = len(away_matches[away_matches['FTR'] == 'D'])
        away_losses = len(away_matches[away_matches['FTR'] == 'H'])
        
        total_wins = home_wins + away_wins
        total_draws = home_draws + away_draws
        total_losses = home_losses + away_losses
        total_matches = len(matches)
        
        # Calculate goals
        home_goals_for = home_matches['FTHG'].sum() if 'FTHG' in home_matches else 0
        home_goals_against = home_matches['FTAG'].sum() if 'FTAG' in home_matches else 0
        away_goals_for = away_matches['FTAG'].sum() if 'FTAG' in away_matches else 0
        away_goals_against = away_matches['FTHG'].sum() if 'FTHG' in away_matches else 0
        
        total_goals_for = home_goals_for + away_goals_for
        total_goals_against = home_goals_against + away_goals_against
        
        return {
            'team': team,
            'matches_played': total_matches,
            'wins': total_wins,
            'draws': total_draws,
            'losses': total_losses,
            'goals_for': int(total_goals_for),
            'goals_against': int(total_goals_against),
            'goal_difference': int(total_goals_for - total_goals_against),
            'points': total_wins * 3 + total_draws,
            'win_rate': round(total_wins / total_matches, 3) if total_matches > 0 else 0,
            'home_record': f'{home_wins}W-{home_draws}D-{home_losses}L',
            'away_record': f'{away_wins}W-{away_draws}D-{away_losses}L',
        }

    def get_recent_form(self, league: str, team: str, n_matches: int = 5) -> List[str]:
        matches = self.get_team_matches(league, team)
        
        if 'Date' in matches.columns:
            matches['Date'] = pd.to_datetime(matches['Date'])
            matches = matches.sort_values('Date', ascending=False)
        
        matches = matches.head(n_matches)
        
        form = []
        for _, match in matches.iterrows():
            if match['HomeTeam'] == team:
                result = match['FTR']
                if result == 'H':
                    form.append('W')
                elif result == 'D':
                    form.append('D')
                else:
                    form.append('L')
            else:
                result = match['FTR']
                if result == 'A':
                    form.append('W')
                elif result == 'D':
                    form.append('D')
                else:
                    form.append('L')
        
        return list(reversed(form))

    def get_league_table(self, league: str, season: Optional[str] = None) -> pd.DataFrame:
        if season:
            data = self.get_season_data(league, season)
        else:
            data = self.load_league_data(league)
        
        teams = set(data['HomeTeam'].unique()) | set(data['AwayTeam'].unique())
        
        table = []
        for team in teams:
            stats = self.calculate_team_stats(league, team, season)
            table.append(stats)
        
        df = pd.DataFrame(table)
        df = df.sort_values(['points', 'goal_difference', 'goals_for'], ascending=False)
        df['position'] = range(1, len(df) + 1)
        
        return df[['position', 'team', 'matches_played', 'wins', 'draws', 'losses',
                   'goals_for', 'goals_against', 'goal_difference', 'points']]
