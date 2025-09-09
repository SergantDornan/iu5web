#include <iostream>
#include <fstream>
#include <string>

int main(int argc, char* argv[]){
	std::string cmd = "lsof -i :8080 > kill_log";
	system(cmd.c_str());
	std::ifstream in("./kill_log");
	std::string line;
	std::string num = "";
	while(std::getline(in, line)){
		if(line.size() > 4 && line[0] == 'm' &&
			line[1] == 'a' && line[2] == 'i' && line[3] == 'n')
		{
			bool get = false;
			for(int i = 4; i < line.size(); ++i){
				if(!get && line[i] != ' ' && line[i] != '\t') get = true;
				if(get && (line[i] == ' ' || line[i] == '\t')) break;
				if(get) num += line[i];
			}
			break;
		}
	}
	in.close();
	std::cout << "Killing process: " << num << std::endl;
	cmd = "kill -9 " + num;
	system(cmd.c_str());
	return 0;
}