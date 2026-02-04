import re
import json
import logging

# Setup Logging
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')

def extract_stations(html_file, output_file):
    try:
        logging.info(f"Reading {html_file}...")
        with open(html_file, "r", encoding="utf-8") as f:
            content = f.read()

        # Regex to capture <option value="CODE|FULL_VALUE">...
        # Example: <option value="PSE|JAKARTA-PSE-PASAR SENEN" >JAKARTA - PSE - PASAR SENEN</option>
        # Match value that contains at least one pipe symbol to filter out junk like "1", "0"
        regex = r'<option\s+value="([^"]+\|[^"]+)"'
        
        matches = re.findall(regex, content)
        logging.info(f"Found {len(matches)} valid station options.")

        station_map = {}
        for val in matches:
            # Value format: CODE|... -> Key: CODE
            parts = val.split('|')
            if len(parts) >= 1:
                code = parts[0].strip()
                if code:
                    station_map[code] = val
                    
        # Manual check for critical stations
        if "PSE" in station_map:
            logging.info(f"Verified PSE: {station_map['PSE']}")
        else:
            logging.warning("PSE not found!")
            
        logging.info(f"Mapped {len(station_map)} unique station codes.")

        with open(output_file, "w", encoding="utf-8") as f:
            json.dump(station_map, f, indent=2)
            
        logging.info(f"Successfully saved to {output_file}")

    except Exception as e:
        logging.error(f"Error: {e}")

if __name__ == "__main__":
    extract_stations("search_page_auth_fixed.html", "stations.json")
