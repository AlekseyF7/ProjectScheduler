    //А, Б, В
        //Ч
//Это пример сообщения. Максимум 7 предметов в день
sch = {
    week_schedule: [

    ]
}

schStr=JSON.stringify(sch)

document.addEventListener("DOMContentLoaded", function() {
    const form = document.getElementById("scheduleForm");

    form.addEventListener("click", function(event) {
        event.preventDefault();
        const classes = document.getElementById("classLetters").value;
        const subjects = document.getElementById("subjectsStr").value;
        const constrains = document.getElementById("constrainsStr").value;

        let msg = {
            promptString: `Сформируй расписание на учебную неделю, в которую входят понедельник, вторник, среда, четверг, пятница, суббота, для школьных классов под буквами: ${classes}. В расписании должны быть следующие предметы и их количество (предмет:количество): ${subjects}, таже укажи продположительное время начала урока, уроки идут с 8 утра до 14 часов дня. В день не может быть больше 6 уроков. Дополнительные требования к расписанию (если далее пусто - пропусти инструкцию): ${constrains}.`
        }
        let msgString = JSON.stringify(msg)

        fetch('http://localhost:8085/create-main', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: msgString
        })
            .then(response => response.text())
            .then(data => {
                console.log(data)
                const textContainer = document.getElementById("week-schedule");
                textContainer.innerText = data;
            })
    });
});
