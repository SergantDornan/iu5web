#include <iostream>
#include <string>
#include <vector>
#include <fstream>
std::string getName(const std::string& path){
	int index = 0;
	for(int i = path.size() -1; i >= 0; --i){
		if(path[i] == '/'){
			index = i + 1;
			break;
		}
	}
	return std::string(path.begin() + index, path.end());
}

const std::vector<std::string> paths = {"./main.go", "./api/server.go",
	"./api/handler/handler.go", "./api/repository/repository.go", "./styles/cards.css",
	"./styles/main.css", "./styles/order.css", "./templates/electrolysisMainPage.html",
	"./templates/electrolysis_card.html", "./templates/order.html"};

int main(){
	std::ofstream out("./prompt");
	out << "У меня есть несколько файлов:" << std::endl;
	for(int i = 0; i < paths.size(); ++i){
		out << getName(paths[i]) << ':' << std::endl;
		out << "```" << std::endl;
		std::string line;
		std::ifstream f(paths[i]);
		while(std::getline(f, line)) out << line << std::endl;
		f.close();
		out << "```" << std::endl;
		out << std::endl;
	}
	out.close();
	return 0;
}