import m3u8
import requests
import os
import sys
from lxml import html
from urllib.parse import urljoin

def fetch_m3u8_url_and_title(page_url):
    headers = {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36'
    }
    response = requests.get(page_url, headers=headers)
    
    if response.status_code != 200:
        raise Exception(f"Unable to load page: {response.status_code}")
    
    tree = html.fromstring(response.content)
    
    video_title_xpath = '/html/body/flo-root/div/div[3]/ng-component/flo-entity-hub-layout/flo-content-right-rail-layout/div[2]/main/flo-filterable-grid/div/flo-grid-container/div/div[1]/flo-video-player-card/h2'
    video_title = tree.xpath(video_title_xpath)
    video_title = video_title[0].text if video_title else "Titre not found"
    
    truncated_title = video_title.split(' 2025 European Jiu-Jitsu IBJJF Championship')[0]
    
    content_url_key = '"contentUrl":"'
    start_idx = response.text.find(content_url_key) + len(content_url_key)
    end_idx = response.text.find('"', start_idx)
    m3u8_url = response.text[start_idx:end_idx] if start_idx != -1 and end_idx != -1 else None
    
    if not m3u8_url:
        raise Exception("Unable to find M3U8 playlist URL")
    
    return truncated_title, m3u8_url

def get_720p_playlist_url(m3u8_url):
    m3u8_obj = m3u8.load(m3u8_url)
    base_url = m3u8_url.rsplit('/', 1)[0] + '/'
    for playlist in m3u8_obj.playlists:
        if playlist.stream_info.resolution == (1280, 720):
            return urljoin(base_url, playlist.uri)
    return None

def download_video(m3u8_url, output_path):
    m3u8_obj = m3u8.load(m3u8_url)
    output_dir = os.path.join(os.path.dirname(__file__), 'downloaded_segments')
    os.makedirs(output_dir, exist_ok=True)

    segment_paths = []
    for segment in m3u8_obj.segments:
        segment_url = urljoin(m3u8_url.rsplit('/', 1)[0] + '/', segment.uri)
        segment_filename = os.path.join(output_dir, os.path.basename(segment.uri))
        response = requests.get(segment_url, stream=True)

        if response.status_code == 200:
            with open(segment_filename, 'wb') as f:
                for chunk in response.iter_content(chunk_size=1024):
                    f.write(chunk)
            segment_paths.append(segment_filename)
            print(f"Downloaded : {segment_filename}")
        else:
            print(f"Download error : {segment_url}")

    concat_file = os.path.join(output_dir, "concat_list.txt")
    with open(concat_file, 'w') as f:
        for segment in segment_paths:
            f.write(f"file '{segment}'\n")

    ffmpeg_path = os.path.join(os.path.dirname(__file__), 'ffmpeg', 'bin', 'ffmpeg.exe')
    os.system(f"{ffmpeg_path} -f concat -safe 0 -i {concat_file} -c copy {output_path}")
    print("Good to go!")

    for segment in segment_paths:
        os.remove(segment)
    os.remove(concat_file)

def process_file_list(file_path):
    with open(file_path, 'r') as f:
        lines = f.readlines()
    current_person = None
    for line in lines:
        line = line.strip()
        if line.startswith('#'):
            current_person = line.lstrip('#').strip()
        elif current_person and line:
            print(f"Assembling {current_person} - {line}")
            title, m3u8_link = fetch_m3u8_url_and_title(line)
            playlist_720p_url = get_720p_playlist_url(m3u8_link)
            if playlist_720p_url:
                video_dir = os.path.join(os.path.dirname(__file__), 'Videos', current_person)
                os.makedirs(video_dir, exist_ok=True)
                output_video = os.path.join(video_dir, f"{title.replace(' ', '_')}.mp4")
                download_video(playlist_720p_url, output_video)
            else:
                print(f"Playlist 1280x720 nort found for {current_person}.")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python script.py <file_list>")
        sys.exit(1)

    file_list = sys.argv[1]
    process_file_list(file_list)
